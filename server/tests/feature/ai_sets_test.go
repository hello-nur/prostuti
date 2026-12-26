package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

// aiQuestion saves a question the AI wrote and a second AI agreed with, waiting for a teacher.
func aiQuestion(t *testing.T, client *laraveltest.Client, chapter models.Chapter, stem string, difficulty int) *models.Question {
	t.Helper()
	q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
		Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: stem, Options: []string{"w", "x", "y", "z"},
		Difficulty: difficulty, Status: models.InReview, Origin: models.FromAI, ExaminerNote: "A second AI agreed.",
	})
	if err != nil {
		t.Fatal(err)
	}

	return q
}

// words make stems that share nothing, so no question counts as a repeat of another.
var words = strings.Fields("falcon ribbon marble tunnel copper violin meadow lantern pepper saddle canyon thimble orchid walnut glacier hammock pigment quarry sparrow turbine")

// writingAI is a fake AI that writes as many questions as it is asked for, and an examiner that agrees and finds each at
// the given level.
func writingAI(t *testing.T, level int) httpclienttest.Answer {
	written := 0
	return httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		body, err := r.JSON[struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}]()
		if err != nil {
			t.Error(err)
			return httpclienttest.Status(500)
		}
		prompt := body.Messages[len(body.Messages)-1].Content
		if strings.HasPrefix(prompt, "Solve each MCQ") {
			var results []map[string]any
			for i := range strings.Count(prompt, `"options"`) {
				results = append(results, map[string]any{"i": i, "correct": 0, "subject_ok": true, "level": level})
			}
			out, _ := json.Marshal(map[string]any{"results": results})
			return groqReply(string(out))
		}
		var n int
		if _, err := fmt.Sscanf(prompt, "Create exactly %d NEW", &n); err != nil {
			t.Errorf("unexpected prompt: %.80s", prompt)
		}
		var questions []map[string]any
		for range n {
			w := words[written%len(words)]
			questions = append(questions, map[string]any{
				"q": strings.Repeat(w+" ", 3) + fmt.Sprint(written), "options": []string{"right " + w, "b", "c", "d"}, "answer": 0, "answer_text": "right " + w, "explanation": "Because.",
			})
			written++
		}
		out, _ := json.Marshal(map[string]any{"questions": questions})
		return groqReply(string(out))
	})
}

// giveKey saves a student's own Groq key, which AI on their account needs.
func giveKey(t *testing.T, client *laraveltest.Client, userID int64) {
	t.Helper()
	key := crypt.NewEncrypted("gsk_own")
	if err := model.Create(client.Context(), &models.AIKey{UserID: userID, GroqKey: &key}); err != nil {
		t.Fatal(err)
	}
}

func askForSet(client *laraveltest.Client, student *models.User, chapter models.Chapter, count, difficulty string) {
	client.ActingAs(student).From("/ai-practice").
		Post("/ai-practice", url.Values{"chapter_id": {id(chapter.ID)}, "count": {count}, "difficulty": {difficulty}, "language": {"en"}}).
		AssertRedirectContains("/tests/")
}

func TestAnAISetTakesSavedQuestionsFirstAndWritesOnlyTheRest(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	fake := httpclienttest.New(client).Respond("api.groq.com/*", writingAI(t, 5))
	for i := range 3 {
		aiQuestion(t, client, chapter, strings.Repeat(words[len(words)-1-i]+" ", 3)+"saved?", 5)
	}
	aiQuestion(t, client, chapter, "Saved easy question?", 2)
	reported := aiQuestion(t, client, chapter, "Reported question?", 5)
	if err := model.Create(client.Context(), &models.Report{QuestionID: reported.ID, Reason: "wrong_answer"}); err != nil {
		t.Fatal(err)
	}

	askForSet(client, &student, chapter, "3", "5")
	first := latestAttempt(t, client, student.ID)
	if *first.AIStatus != models.AIReady || first.Total != 3 {
		t.Fatalf("want a ready set of 3, got %+v", first)
	}
	fake.AssertNothingSent()
	client.AssertDatabaseMissing("attempt_answers", db.Values{"attempt_id": first.ID, "question_id": reported.ID})

	// The student has met those now, so the next set is written, at the difficulty and in the number asked for.
	askForSet(client, &student, chapter, "8", "5")
	second := latestAttempt(t, client, student.ID)
	if second.ID == first.ID || *second.AIStatus != models.AIReady || second.Total != 8 {
		t.Fatalf("want a ready set of exactly 8, got %+v", second)
	}
	repeats, err := db.Select[int64](client.Context(), `select question_id from attempt_answers where attempt_id in (?, ?)
		group by question_id having count(*) > 1`, first.ID, second.ID)
	if err != nil || len(repeats) > 0 {
		t.Errorf("want no question in both sets, got %v (%v)", repeats, err)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := string(r.Body)
		return strings.Contains(body, "VERY HARD") && strings.Contains(body, "Motion") && strings.Contains(body, "Physics")
	})
}

func TestAHardSetTurnsDownEasyQuestions(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	httpclienttest.New(client).Respond("api.groq.com/*", writingAI(t, 1))
	if _, err := db.Table("questions").WhereEq("chapter_id", chapter.ID).Update(client.Context(), db.Values{"difficulty": 1}); err != nil {
		t.Fatal(err)
	}

	askForSet(client, &student, chapter, "5", "5")
	if a := latestAttempt(t, client, student.ID); *a.AIStatus != models.AIFailed || a.Total != 0 {
		t.Fatalf("want no easy question passed off as very hard, got %+v", a)
	}
}

func TestSetsMadeSideBySideKeepToTheirOwnPages(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	physics, chemistry := chapterOf(t, client, "ssc_phy", 2), chapterOf(t, client, "ssc_che", 3)
	queued := queuetest.New(client)
	askForSet(client, &student, physics, "5", "4")
	first := latestAttempt(t, client, student.ID)
	askForSet(client, &student, chemistry, "3", "1")
	second := latestAttempt(t, client, student.ID)
	queued.AssertPushedTimes[jobs.PrepareAIPractice](2)
	if q := (jobs.PrepareAIPractice{}).JobOptions().Queue; q != jobs.Queues[0] {
		t.Errorf("want students' sets first in line, got the %q queue", q)
	}

	// Each page tells its own request, and questions reach only the set they were written for.
	q := aiQuestion(t, client, physics, "Which one belongs to the first set?", 4)
	if open, err := actions.AddToAISet(client.Context(), first.ID, q.ID); err != nil || !open {
		t.Fatalf("want the question taken, got %v, %v", open, err)
	}
	as := client.ActingAs(&student)
	as.Get("/tests/"+id(first.ID)).AssertOK().AssertProp("attempt.id", first.ID).
		AssertProp("writing.count", 5).AssertProp("writing.ready", 1).AssertProp("writing.chapters.0", physics.In("bn").Name).
		AssertProp("questions.0.id", q.ID)
	as.Get("/tests/"+id(second.ID)).AssertOK().AssertProp("attempt.id", second.ID).
		AssertProp("writing.count", 3).AssertProp("writing.ready", 0).AssertProp("writing.chapters.0", chemistry.In("bn").Name).
		AssertInertiaMatches(func(p *webtest.JSON) { p.Count("questions", 0).Etc() })

	// Practice can begin before the rest is there, but not be handed in.
	option, err := model.Query[models.QuestionOption]().WhereEq("question_id", q.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.From("/tests/"+id(first.ID)).Put(fmt.Sprintf("/tests/%d/answers/%d", first.ID, q.ID), url.Values{"option_id": {id(option.ID)}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("attempt_answers", db.Values{"attempt_id": first.ID, "option_id": option.ID})
	// The app still waits for the whole set.
	tokenBrowser(t, client, &student).GetJSON("/api/v1/attempts/"+id(first.ID)).AssertOK().
		AssertJSONPath("attempt.ai_status", "pending").AssertJSONPath("attempt.total", 0.0).AssertJSONCount("questions", 0)

	// A set nothing works on any more opens with what it has instead of loading forever; an empty one says it failed.
	if _, err := db.Table("attempts").WhereIn("id", []int64{first.ID, second.ID}).
		Update(client.Context(), db.Values{"created_at": time.Now().Add(-actions.SetLongest - time.Minute)}); err != nil {
		t.Fatal(err)
	}
	as.Get("/tests/" + id(first.ID)).AssertRedirect("/tests/" + id(first.ID))
	as.Get("/tests/" + id(second.ID)).AssertRedirect("/tests/" + id(second.ID))
	as.Get("/tests/"+id(first.ID)).AssertOK().AssertProp("attempt.ai_status", "ready").AssertProp("writing", nil)
	as.Get("/tests/"+id(second.ID)).AssertOK().AssertProp("attempt.ai_status", "failed")
}

func TestATimedAITestHidesItsQuestionsUntilTheClockStarts(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	queuetest.New(client)
	test := func(count string) *webtest.Response {
		return client.ActingAs(&student).From("/tests/new").Post("/tests", url.Values{
			"mode": {"mock"}, "source": {"ai"}, "ai_chapter_ids[0]": {id(chapter.ID)}, "count": {count}, "minutes": {"10"}, "difficulty": {"3"}, "ai_language": {"en"},
		})
	}
	test("35").AssertRedirectBackWithErrors("count")
	test("5").AssertRedirectContains("/tests/")
	attempt := latestAttempt(t, client, student.ID)
	q := aiQuestion(t, client, chapter, "Hidden until the clock starts?", 3)
	if _, err := actions.AddToAISet(client.Context(), attempt.ID, q.ID); err != nil {
		t.Fatal(err)
	}
	page := "/tests/" + id(attempt.ID)
	client.ActingAs(&student).Get(page).AssertOK().AssertProp("writing.ready", 1).
		AssertInertiaMatches(func(p *webtest.JSON) { p.Count("questions", 0).Etc() })

	if err := actions.CloseAISet(client.Context(), attempt.ID, nil); err != nil {
		t.Fatal(err)
	}
	// The student may be on another page by now, so the clock waits for them.
	if ready := latestAttempt(t, client, student.ID); ready.DeadlineAt != nil {
		t.Errorf("want no clock before the student opens the test, got %s", ready.DeadlineAt)
	}
	if at := client.ActingAs(&student).Get(page).AssertOK().AssertProp("questions.0.id", q.ID).Prop[string]("attempt.deadline_at"); at == "" {
		t.Error("want the clock to run")
	}
}

func TestABusyModelHandsOverToTheNextAtOnce(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	busy := httpclienttest.JSON(map[string]any{"error": map[string]string{"message": "Rate limit reached. Please try again in 25s."}}).WithStatus(429)
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(busy, groqReply("Speed has no direction.")))
	as := client.ActingAs(&student).From("/tutor")
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)

	started := time.Now()
	as.Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"Why is speed a scalar?"}}).AssertRedirectBackWithoutErrors()
	if took := time.Since(started); took > 5*time.Second {
		t.Errorf("want an answer without waiting out the limit, took %s", took)
	}
	client.AssertDatabaseHas("tutor_messages", db.Values{"chat_id": chat.ID, "role": "assistant", "content": "Speed has no direction."})
}

func TestTheTutorSeesItsOwnEarlierAnswersAndStreamsTheNext(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	var questions strings.Builder
	for i := range 25 {
		fmt.Fprintf(&questions, "%d. Question about %s\n", i+1, words[i%len(words)])
	}
	list := strings.TrimSpace(questions.String())
	fake := httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(list),
		httpclienttest.Text("data: {\"choices\":[{\"delta\":{\"content\":\"1. falcon: \"}}]}\n\n"+
			"data: {\"choices\":[{\"delta\":{\"content\":\"a bird\"}}]}\n\ndata: [DONE]\n\n").WithHeader("Content-Type", "text/event-stream"),
	))
	as := client.ActingAs(&student).From("/tutor")
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)
	as.Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"Give me 25 questions"}}).AssertRedirectBackWithoutErrors()

	stream := as.Post(fmt.Sprintf("/tutor/chats/%s/replies", chat.UUID), url.Values{"message": {"Now answer these 25"}}).AssertOK()
	stream.AssertSeeHTML(`"text":"1. falcon: "`).AssertSeeHTML(`"text":"a bird"`).AssertSeeHTML("event: done")
	client.AssertDatabaseHas("tutor_messages", db.Values{"chat_id": chat.ID, "role": "assistant", "content": "1. falcon: a bird"})

	sent := fake.Sent()
	body, err := sent[len(sent)-1].JSON[struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}]()
	if err != nil {
		t.Fatal(err)
	}
	if len(body.Messages) != 4 || body.Messages[2].Role != "assistant" || body.Messages[2].Content != list || body.Messages[3].Content != "Now answer these 25" {
		t.Errorf("want the 25 questions sent back as the tutor's own turn, got %+v", body.Messages)
	}
}

func TestAnAISetStartsWithPastExamQuestionsAndSaysWhereTheyCame(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	httpclienttest.New(client).Respond("api.groq.com/*", writingAI(t, 3))
	dhaka := addPaper(t, client, admin, paperForm("SSC", "Dhaka", 2024, chapter.SubjectID))
	past := map[int64]bool{}
	for i := range 12 {
		q := onPaper(t, client, dhaka, chapter, models.MCQ, fmt.Sprint(i+1))
		past[q.ID] = true
		// Questions of nearly the same words never share a set.
		if err := model.Update(client.Context(), &q, db.Values{"stem": strings.Repeat(words[i]+" ", 3) + "came"}); err != nil {
			t.Fatal(err)
		}
	}
	// A paper that lost its rights brings no question into a set.
	sylhet := addPaper(t, client, admin, paperForm("SSC", "Sylhet", 2023, chapter.SubjectID))
	denied := onPaper(t, client, sylhet, chapter, models.MCQ, "1")
	if err := model.Update(client.Context(), &sylhet, db.Values{"rights_status": models.PaperRightsDenied}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&student).From("/subjects/ssc_phy").Post("/tests", url.Values{
		"mode": {"practice"}, "source": {"ai"}, "ai_chapter_ids[0]": {id(chapter.ID)}, "count": {"20"}, "difficulty": {"3"}, "ai_language": {"en"},
	}).AssertRedirectContains("/tests/")
	set := latestAttempt(t, client, student.ID)
	if *set.AIStatus != models.AIReady || set.Total != 20 {
		t.Fatalf("want all 20 questions asked for, got %+v", set)
	}
	client.AssertDatabaseMissing("attempt_answers", db.Values{"attempt_id": set.ID, "question_id": denied.ID})

	// A source typed on a question the AI wrote is not shown.
	written, err := db.Select[int64](client.Context(), `select question_id from attempt_answers where attempt_id = ? and position = 10`, set.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.QuestionSource{QuestionID: written[0], Exam: "SSC", Board: new("Dhaka"), Year: new(2020)}); err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(&student).Get("/tests/" + id(set.ID)).AssertOK()
	for i := range 20 {
		at := fmt.Sprintf("questions.%d.", i)
		if i < 10 {
			page.AssertProp(at+"from_ai", false).AssertProp(at+"sources.0.board", "Dhaka").AssertProp(at+"sources.0.year", 2024)
			continue
		}
		page.AssertProp(at+"from_ai", true).AssertPropMissing(at + "sources")
	}

	// A timed test keeps the source back until it is handed in, since the answer could be looked up.
	client.ActingAs(&student).From("/tests/new").Post("/tests", url.Values{
		"mode": {"mock"}, "source": {"ai"}, "ai_chapter_ids[0]": {id(chapter.ID)}, "count": {"5"}, "minutes": {"5"}, "difficulty": {"3"}, "ai_language": {"en"},
	}).AssertRedirectContains("/tests/")
	test := latestAttempt(t, client, student.ID)
	as := client.ActingAs(&student)
	first := as.Get("/tests/" + id(test.ID)).AssertOK().AssertPropMissing("questions.0.sources").Prop[int64]("questions.0.id")
	if !past[first] {
		t.Errorf("want one of the two past questions left first, got %d", first)
	}
	as.From("/tests/"+id(test.ID)).Post("/tests/"+id(test.ID)+"/submission", url.Values{}).AssertRedirect("/tests/" + id(test.ID))
	as.Get("/tests/"+id(test.ID)).AssertOK().AssertProp("questions.0.sources.0.board", "Dhaka")
}
