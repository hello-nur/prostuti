package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

const batchStem = "A car covers 100 m in 20 s. What is its average speed?"

func TestWritingQuestionsQueuesABatch(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	chapter := chapterOf(t, client, "ssc_phy", 2)

	client.ActingAs(&reviewer).From("/admin/ai").Post("/admin/ai", url.Values{
		"chapter_id": {id(chapter.ID)}, "count": {"5"}, "difficulty": {"3"}, "language": {"en"},
	}).AssertRedirectBackWithoutErrors()

	batch, err := model.Query[models.AIBatch]().WhereEq("user_id", reviewer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if batch.Status != models.BatchQueued || batch.Count != 5 || batch.ChapterID != chapter.ID {
		t.Fatalf("want a queued batch of 5, got %+v", batch)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.GenerateDrafts]) bool {
		return job.Job.BatchID != nil && *job.Job.BatchID == batch.ID
	})

	client.ActingAs(&reviewer).Get("/admin/ai").AssertOK().
		AssertProp("batches.total", 1).
		AssertProp("batches.data.0.status", "queued")
}

func TestAFinishedBatchRingsTheBellUntilItIsOpened(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	batch := writeBatch(t, client, &reviewer)
	page := fmt.Sprintf("/admin/ai/%d", batch.ID)

	client.AssertDatabaseHas("ai_batches", db.Values{"id": batch.ID, "status": "done", "saved": 1})
	client.AssertDatabaseHas("ai_requests", db.Values{"ai_batch_id": batch.ID, "purpose": "write"})
	client.AssertDatabaseHas("ai_requests", db.Values{"ai_batch_id": batch.ID, "purpose": "examine"})
	client.AssertDatabaseHas("questions", db.Values{"ai_batch_id": batch.ID, "stem": batchStem, "status": "review"})

	client.ActingAs(&reviewer).Get("/admin").AssertOK().
		AssertProp("alerts.0.href", page).
		AssertProp("alerts.0.count", 1)

	client.ActingAs(&reviewer).Get(page).AssertOK().
		AssertInertia("Admin/AI/Show").
		AssertProp("batch.status", "done").
		AssertProp("questions.0.stem", batchStem).
		AssertProp("calls.0.purpose", "write")

	client.ActingAs(&reviewer).Get("/admin").AssertOK().
		AssertProp("alerts.0.href", "/admin/review")
}

func TestAFailedBatchKeepsItsError(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	batch := queuedBatch(t, client, &reviewer)

	if err := (jobs.GenerateDrafts{BatchID: &batch.ID}).Failed(client.Context(), errors.New("the AI is down")); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("ai_batches", db.Values{"id": batch.ID, "status": "failed", "error": "the AI is down"})
	client.ActingAs(&reviewer).Get("/admin").AssertOK().
		AssertProp("alerts.0.href", fmt.Sprintf("/admin/ai/%d", batch.ID))
}

func TestReviewersSaveAWholeBatchOrSingleQuestions(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	batch := writeBatch(t, client, &reviewer)
	page := fmt.Sprintf("/admin/ai/%d", batch.ID)
	question, err := model.Query[models.Question]().WhereEq("ai_batch_id", batch.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	saved := db.Values{"user_id": reviewer.ID, "question_id": question.ID}

	client.ActingAs(&reviewer).From(page).Post(page+"/bookmarks", nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("bookmarks", saved)
	client.ActingAs(&reviewer).Get("/admin/saved").AssertOK().AssertProp("bookmarks.data.0.id", question.ID)

	client.ActingAs(&reviewer).From(page).Delete(page + "/bookmarks").AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("bookmarks", saved)

	client.ActingAs(&reviewer).From(page).Post("/bookmarks", url.Values{"question_id": {id(question.ID)}}).AssertRedirectBackWithoutErrors()
	mark, err := model.Query[models.Bookmark]().WhereEq("user_id", reviewer.ID).WhereEq("question_id", question.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&reviewer).Get(page).AssertOK().AssertProp("questions.0.bookmark_id", mark.ID)
}

func queuedBatch(t *testing.T, client *laraveltest.Client, reviewer *models.User) models.AIBatch {
	t.Helper()
	batch := models.AIBatch{
		UserID: &reviewer.ID, ChapterID: chapterOf(t, client, "ssc_phy", 2).ID,
		Count: 1, Difficulty: 3, Language: "en", Status: models.BatchQueued,
	}
	if err := model.Create(client.Context(), &batch); err != nil {
		t.Fatal(err)
	}

	return batch
}

// writeBatch runs a one-question batch against a fake AI that writes one question and confirms it.
func writeBatch(t *testing.T, client *laraveltest.Client, reviewer *models.User) models.AIBatch {
	t.Helper()
	batch := queuedBatch(t, client, reviewer)
	writer := `{"questions":[{"q":"` + batchStem + `","options":["5 m/s","2 m/s","20 m/s","50 m/s"],"answer":0,"answer_text":"5 m/s","explanation":"100 ÷ 20 = 5 m/s."}]}`
	examiner := `{"results":[{"i":0,"correct":0,"subject_ok":true}]}`
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(writer), groqReply(examiner),
	).WhenEmpty(httpclienttest.Status(503)))

	client.Attempt(jobs.GenerateDrafts{
		ChapterID: batch.ChapterID, Count: 1, Difficulty: 3, Language: "en", UserID: &reviewer.ID, BatchID: &batch.ID,
	}).AssertSucceeded()

	return batch
}

func TestAnswersGroqRejectsAsBadJSONAreStillUsed(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	batch := queuedBatch(t, client, &reviewer)
	stem := "Read the statements:\ni) Speed is a scalar\nii) Velocity is a vector\nWhich is correct?"
	writer := `{"questions":[{"q":"` + stem + `","options":["i only","ii only","i and ii","none"],"answer":2,"answer_text":"i and ii"}]}`
	rejected := httpclienttest.JSON(map[string]any{"error": map[string]string{
		"message": "Failed to validate JSON.", "code": "json_validate_failed", "failed_generation": writer,
	}}).WithStatus(400)
	examiner := `{"results":[{"i":0,"correct":2,"subject_ok":true}]}`
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		rejected, groqReply(examiner),
	).WhenEmpty(httpclienttest.Status(503)))

	client.Attempt(jobs.GenerateDrafts{
		ChapterID: batch.ChapterID, Count: 1, Difficulty: 3, Language: "en", UserID: &reviewer.ID, BatchID: &batch.ID,
	}).AssertSucceeded()

	client.AssertDatabaseHas("questions", db.Values{"ai_batch_id": batch.ID, "stem": stem})
	client.AssertDatabaseHas("ai_batches", db.Values{"id": batch.ID, "status": "done", "saved": 1})
}

const dayLimit = "Rate limit reached for model openai/gpt-oss-120b on tokens per day (TPD): Limit 200000, Used 199000, " +
	"Requested 3000. Please try again in 14m24s. Upgrade at https://console.groq.com/settings/billing"

func groqRefusal(message string) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"error": map[string]string{"message": message}}).WithStatus(429)
}

func TestARequestThatMeetsTheDayLimitKeepsAndShowsWhatItSaved(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	batch := queuedBatch(t, client, &reviewer)
	writer := `{"questions":[{"q":"` + batchStem + `","options":["5 m/s","2 m/s","20 m/s","50 m/s"],"answer":0,"answer_text":"5 m/s","explanation":"100 ÷ 20 = 5 m/s."}]}`
	examiner := `{"results":[{"i":0,"correct":0,"subject_ok":true}]}`

	calls := 0
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		calls++
		switch calls {
		case 1:
			return groqReply(writer)
		case 2:
			return groqReply(examiner)
		case 3:
			client.AssertDatabaseHas("ai_batches", db.Values{"id": batch.ID, "status": "running", "saved": 1})
		}
		return groqRefusal(dayLimit)
	}))

	client.Attempt(jobs.GenerateDrafts{
		ChapterID: batch.ChapterID, Count: 5, Difficulty: 3, Language: "en", UserID: &reviewer.ID, BatchID: &batch.ID,
	}).AssertSucceeded()

	if calls < 3 {
		t.Fatalf("want the AI asked again after the first question, got %d calls", calls)
	}
	client.AssertDatabaseHas("ai_batches", db.Values{
		"id": batch.ID, "status": "done", "saved": 1, "error": "Today's free AI limit is used up. Try again in a few hours.",
	})
}

func TestARequestRefusedFromTheStartSaysTheDayLimitIsUsedUp(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	batch := queuedBatch(t, client, &reviewer)
	httpclienttest.New(client).Respond("api.groq.com/*", groqRefusal(dayLimit))

	saved, err := jobs.GenerateDrafts{ChapterID: batch.ChapterID, Count: 5, Difficulty: 3, Language: "en", BatchID: &batch.ID}.Run(client.Context())
	if saved != 0 || err == nil || err.Error() != "Today's free AI limit is used up. Try again in a few hours." {
		t.Fatalf("want the day limit as the reason, got %d saved and %v", saved, err)
	}
}

func TestStaffChooseTheKindAndTheYearsOfTheQuestions(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	chapter := chapterOf(t, client, "ssc_phy", 2)
	form := func(focus, from, to string) url.Values {
		return url.Values{"chapter_id": {id(chapter.ID)}, "count": {"5"}, "difficulty": {"3"}, "language": {"en"},
			"focus": {focus}, "year_from": {from}, "year_to": {to}}
	}
	client.ActingAs(&reviewer).From("/admin/ai").Post("/admin/ai", form("past", "2024", "2025")).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("ai_batches", db.Values{"focus": "past", "year_from": 2024, "year_to": 2025})
	queued.AssertPushed(func(job queuetest.Job[jobs.GenerateDrafts]) bool {
		f := job.Job.Focus
		return f.Kind == "past" && f.YearFrom != nil && *f.YearFrom == 2024 && *f.YearTo == 2025
	})

	client.ActingAs(&reviewer).From("/admin/ai").Post("/admin/ai", form("past", "2025", "2024")).AssertRedirectBackWithErrors("year_from")
	client.ActingAs(&reviewer).From("/admin/ai").Post("/admin/ai", form("past", "2024", fmt.Sprint(time.Now().Year()+1))).AssertRedirectBackWithErrors("year_from")
	client.ActingAs(&reviewer).From("/admin/ai").Post("/admin/ai", form("secret", "0", "0")).AssertRedirectBackWithErrors("focus")

	client.ActingAs(&reviewer).Get("/admin/ai").AssertOK().
		AssertProp("batches.data.0.year_from", 2024).
		AssertProp("classes.0.slug", "ssc-science")
}

func TestTheAIWritesOnTheTopicsOfTheChosenYears(t *testing.T) {
	client := tests.New(t)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	askedPaper(t, client, chapter, "Dhaka", 2025, "Average speed of a car", "Free fall from rest")
	askedPaper(t, client, chapter, "Rajshahi", 2025, "Free fall from rest")
	askedPaper(t, client, chapter, "Dhaka", 2022, "Graph of distance and time")

	var prompt string
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		if prompt == "" {
			prompt = string(r.Body)
		}
		return groqRefusal(dayLimit)
	}))
	year := 2025
	_, _ = jobs.GenerateDrafts{ChapterID: chapter.ID, Count: 5, Difficulty: 3, Language: "en",
		Focus: jobs.Focus{Kind: "most", YearFrom: &year, YearTo: &year}}.Run(client.Context())

	fall, speed := strings.Index(prompt, "Free fall from rest"), strings.Index(prompt, "Average speed of a car")
	if fall < 0 || speed < fall {
		t.Errorf("want the topic of two papers before the topic of one, got %s", prompt)
	}
	if strings.Contains(prompt, "Graph of distance and time") {
		t.Error("a topic of another year must not be asked for")
	}
	if !strings.Contains(prompt, "again and again in 2025") {
		t.Errorf("want the prompt to name the year, got %s", prompt)
	}
}
