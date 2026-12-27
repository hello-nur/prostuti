package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/settings"
	"app/tests"
)

const (
	paperURL   = "https://papers.example.org/ssc-2025-dhaka-physics"
	paperTitle = "SSC Physics MCQ 2025 Dhaka Board with answers"
)

// paperPage answers a web search with one page that asked about the given topics.
func paperPage(title string, topics ...ai.PaperTopic) httpclienttest.Response {
	answer, _ := json.Marshal(map[string]any{"url": paperURL, "topics": topics})

	return httpclienttest.JSON(map[string]any{"choices": []map[string]any{{"message": map[string]any{
		"content": string(answer),
		"executed_tools": []map[string]any{
			{"name": "browser.search", "search_results": map[string]any{"results": []map[string]string{{"title": title, "url": paperURL}}}},
			{"name": "browser.open", "output": "L0: \nL1: URL:\nL2: " + paperURL + "\nL3: 1. A question"},
		},
	}}}})
}

// askedPaper saves a board paper that was read already, with the topics it asked.
func askedPaper(t *testing.T, client *laraveltest.Client, chapter models.Chapter, board string, year int, topics ...string) models.AskedPaper {
	t.Helper()
	paper := models.AskedPaper{SubjectID: chapter.SubjectID, Exam: "SSC", Board: board, Year: year, Status: models.BatchQueued, TriedAt: time.Now()}
	if err := model.Create(client.Context(), &paper); err != nil {
		t.Fatal(err)
	}
	found := ai.PaperTopics{URL: fmt.Sprintf("https://papers.example.org/%s-%d", board, year), Title: fmt.Sprintf("SSC %s Board %d", board, year)}
	for _, topic := range topics {
		found.Topics = append(found.Topics, ai.PaperTopic{Chapter: chapter.Number, Topic: topic})
	}
	if err := actions.SaveAskedTopics(client.Context(), &paper, []models.Chapter{chapter}, found); err != nil {
		t.Fatal(err)
	}

	return paper
}

func papersADay(t *testing.T, client *laraveltest.Client, n int) {
	t.Helper()
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg.AskedPapersPerDay = n
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
}

func TestTheAILooksUpOneBoardPaperOnceForEveryone(t *testing.T) {
	client := tests.New(t)
	papersADay(t, client, 1)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	searches := 0
	write := writingAI(t, 3).(httpclienttest.AnswerFunc)
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		if !strings.Contains(string(r.Body), "browser_search") {
			return write(r)
		}
		searches++
		if got := r.Header.Get("Authorization"); got != "Bearer test-groq-key" {
			t.Errorf("want the site's key for a search that serves everyone, got %q", got)
		}
		return paperPage(paperTitle, ai.PaperTopic{Chapter: 2, Topic: "Speed and velocity"}, ai.PaperTopic{Chapter: 2, Topic: "Speed and velocity "}, ai.PaperTopic{Chapter: 99, Topic: "No such chapter"})
	}))

	askForSet(client, &student, chapter, "3", "3")
	if set := latestAttempt(t, client, student.ID); *set.AIStatus != models.AIReady || set.Total != 3 {
		t.Fatalf("want a ready set of 3, got %+v", set)
	}
	// The first board of the newest year was asked for, but the page is about 2025.
	paper, err := model.Query[models.AskedPaper]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if searches != 1 || paper.Board != "Dhaka" || paper.Year != time.Now().Year() {
		t.Fatalf("want one search for the newest Dhaka paper, got %d and %+v", searches, paper)
	}
	if paper.Status != models.BatchFailed || *paper.Error != ai.ErrNoPaper.Error()+"; opened: "+paperTitle {
		t.Errorf("want a page about another year turned down, got %+v", paper)
	}

	// The day's one search is used, so the next set starts none.
	askForSet(client, &student, chapter, "3", "3")
	if searches != 1 {
		t.Errorf("want no second search today, got %d", searches)
	}

	// The page is taken for the paper it names, and a paper is read once.
	paper = models.AskedPaper{SubjectID: chapter.SubjectID, Exam: "SSC", Board: "Dhaka", Year: 2025, Status: models.BatchQueued, TriedAt: time.Now()}
	if time.Now().Year() == 2025 {
		t.Skip("the page would be the newest one")
	}
	if err := model.Create(client.Context(), &paper); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := (jobs.ReadPaper{PaperID: paper.ID}).Handle(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseHas("asked_papers", db.Values{"id": paper.ID, "status": "done", "url": paperURL, "title": paperTitle})
	client.AssertDatabaseCount("asked_topics", 1)
	client.AssertDatabaseHas("asked_topics", db.Values{"chapter_id": chapter.ID, "name": "Speed and velocity"})
	// So few topics are not a whole paper, so the AI is sent once more, but never again after that.
	if searches != 3 {
		t.Errorf("want the paper read in two searches, got %d in all", searches)
	}
}

func TestQuestionsAreWrittenOnTheTopicsBoardsAskedMostAndSaySo(t *testing.T) {
	client := tests.New(t)
	student, other := client.Create(factories.Student), client.Create(factories.Student)
	giveKey(t, client, student.ID)
	giveKey(t, client, other.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	askedPaper(t, client, chapter, "Dhaka", 2024, "Free fall", "Displacement")
	askedPaper(t, client, chapter, "Sylhet", 2025, "Displacement")
	hidden := askedPaper(t, client, chapter, "Rajshahi", 2025, "Displacement", "Uniform acceleration")
	if err := model.Update(client.Context(), &hidden, db.Values{"hidden": true}); err != nil {
		t.Fatal(err)
	}

	var prompts []string
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		body, _ := r.JSON[struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}]()
		prompt := body.Messages[len(body.Messages)-1].Content
		prompts = append(prompts, prompt)
		if strings.HasPrefix(prompt, "Solve each MCQ") {
			// The examiner finds the third question is not about its topic, and the fourth a repeat.
			return groqReply(`{"results": [
				{"i": 0, "correct": 0, "subject_ok": true, "level": 3, "repeats": false, "topic_ok": true},
				{"i": 1, "correct": 0, "subject_ok": true, "level": 3, "repeats": false, "topic_ok": true},
				{"i": 2, "correct": 0, "subject_ok": true, "level": 3, "repeats": false, "topic_ok": false},
				{"i": 3, "correct": 0, "subject_ok": true, "level": 3, "repeats": true, "topic_ok": true}]}`)
		}
		var questions []map[string]any
		for i, topic := range []int{1, 2, 1, 1} {
			w := words[(len(prompts)*4+i)%len(words)]
			questions = append(questions, map[string]any{"q": strings.Repeat(w+" ", 4), "options": []string{"right", "b", "c", "d"}, "answer": 0,
				"answer_text": "right", "explanation": "Because.", "topic": topic})
		}
		out, _ := json.Marshal(map[string]any{"questions": questions})
		return groqReply(string(out))
	}))

	askForSet(client, &student, chapter, "3", "3")
	set := latestAttempt(t, client, student.ID)
	if *set.AIStatus != models.AIReady || set.Total != 3 {
		t.Fatalf("want a ready set of 3, got %+v", set)
	}
	if !strings.Contains(prompts[0], "1. Displacement\n2. Free fall\n") || strings.Contains(prompts[0], "Uniform acceleration") {
		t.Errorf("want the most asked topics first and none of a hidden paper, got %s", prompts[0])
	}
	if !strings.Contains(prompts[1], `"topic":"Displacement"`) {
		t.Errorf("want the examiner to check the topic, got %s", prompts[1])
	}
	client.ActingAs(&student).Get("/tests/"+id(set.ID)).AssertOK().
		AssertProp("questions.0.asked_in.0.board", "Sylhet").AssertProp("questions.0.asked_in.0.year", 2025).
		AssertProp("questions.0.asked_in.0.url", "https://papers.example.org/Sylhet-2025").AssertProp("questions.0.asked_in.1.board", "Dhaka").
		AssertProp("questions.1.asked_in.0.board", "Dhaka").AssertPropMissing("questions.1.asked_in.1").
		AssertPropMissing("questions.2.asked_in").AssertPropMissing("questions.0.sources")

	// Another student gets the saved ones without another AI call, the most asked topic first.
	calls := len(prompts)
	askForSet(client, &other, chapter, "3", "3")
	second := latestAttempt(t, client, other.ID)
	if second.Total != 3 || len(prompts) != calls {
		t.Fatalf("want 3 saved questions and no AI call, got %d and %d calls", second.Total, len(prompts)-calls)
	}
	client.ActingAs(&other).Get("/tests/"+id(second.ID)).AssertOK().AssertProp("questions.0.asked_in.0.board", "Sylhet")
}

func TestASetHasNoQuestionTwiceInOtherWords(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	httpclienttest.New(client).Respond("api.groq.com/*", writingAI(t, 3))
	aiQuestion(t, client, chapter, "Which quantity has both size and direction in motion?", 3)
	aiQuestion(t, client, chapter, "In motion, which quantity has both size and direction?", 3)

	askForSet(client, &student, chapter, "5", "3")
	set := latestAttempt(t, client, student.ID)
	if set.Total != 5 {
		t.Fatalf("want 5 questions, got %+v", set)
	}
	stems, err := db.Select[string](client.Context(), `select q.stem from questions q join attempt_answers a on a.question_id = q.id where a.attempt_id = ?`, set.ID)
	if err != nil {
		t.Fatal(err)
	}
	same := slices.DeleteFunc(stems, func(s string) bool { return !strings.Contains(s, "both size and direction") })
	if len(same) != 1 {
		t.Errorf("want one of the two that ask the same, got %v", same)
	}
}

func TestStaffCheckTheTopicsAndHideWrongOnes(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	paper := askedPaper(t, client, chapter, "Dhaka", 2024, "Free fall")
	topic, err := model.Query[models.AskedTopic]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	httpclienttest.New(client).Respond("api.groq.com/*", paperPage(fmt.Sprintf("SSC Physics %d Dhaka Board", time.Now().Year()), ai.PaperTopic{Chapter: 2, Topic: "The free fall"}))

	client.ActingAs(&student).Get("/admin/asked-topics").AssertForbidden()
	as := client.ActingAs(&admin)
	as.Get("/admin/asked-topics?subject=ssc_phy").AssertOK().AssertProp("current", "ssc_phy").AssertProp("papers.0.board", "Dhaka").
		AssertProp("topics.0.name", "Free fall").AssertProp("topics.0.paper_ids.0", paper.ID).AssertProp("browses", true)

	from := as.From("/admin/asked-topics")
	from.Put("/admin/asked-topics/papers/"+id(paper.ID), url.Values{"hidden": {"1"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("asked_papers", db.Values{"id": paper.ID, "hidden": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "asked_paper.updated"})
	as.Get("/admin/asked-topics?subject=ssc_phy").AssertOK().AssertPropMissing("topics.0.paper_ids.0")
	from.Put("/admin/asked-topics/"+id(topic.ID), url.Values{"hidden": {"1"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("asked_topics", db.Values{"id": topic.ID, "hidden": true})

	from.Post("/admin/asked-topics/"+id(chapter.SubjectID), url.Values{}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("asked_papers", db.Values{"board": "Dhaka", "year": time.Now().Year(), "status": "done"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "asked_paper.requested"})
	// Nearly the same name is the same topic, which stays hidden.
	client.AssertDatabaseCount("asked_topics", 1)

	from.Put("/admin/asked-topics", url.Values{"per_day": {"500"}}).AssertRedirectBackWithErrors("per_day")
	from.Put("/admin/asked-topics", url.Values{"per_day": {"6"}}).AssertRedirectBackWithoutErrors()
	if cfg, err := settings.Get(client.Context()); err != nil || cfg.AskedPapersPerDay != 6 {
		t.Errorf("want 6 papers a day, got %d (%v)", cfg.AskedPapersPerDay, err)
	}
}

func TestBoardPapersWaitWhenTheDaysShareOfTheAIIsUsed(t *testing.T) {
	client := tests.New(t)
	papersADay(t, client, 3)
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Pool.DailyTokens = 1000
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.AIRequest{Provider: "groq", Model: "openai/gpt-oss-120b", Purpose: ai.PaperRead, Tokens: 1000}); err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	fake := httpclienttest.New(client).Respond("api.groq.com/*", writingAI(t, 3))

	askForSet(client, &student, chapterOf(t, client, "ssc_phy", 2), "3", "3")
	if set := latestAttempt(t, client, student.ID); set.Total != 3 {
		t.Fatalf("want the student's own set made all the same, got %+v", set)
	}
	client.AssertDatabaseCount("asked_papers", 0)
	fake.AssertNotSent(func(r *httpclienttest.Request) bool { return strings.Contains(string(r.Body), "browser_search") })
}
