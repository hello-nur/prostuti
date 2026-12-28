package feature_test

import (
	"os"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

// TestRealAIWritesCheckedQuestions calls the real AI providers. It runs only when REAL_GROQ_KEY or REAL_GEMINI_KEY is set.
func TestRealAIWritesCheckedQuestions(t *testing.T) {
	groq, gemini := os.Getenv("REAL_GROQ_KEY"), os.Getenv("REAL_GEMINI_KEY")
	if groq == "" && gemini == "" {
		t.Skip("set REAL_GROQ_KEY or REAL_GEMINI_KEY to run against the real AI")
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq, "GEMINI_API_KEY": gemini}))
	reviewer := client.Create(factories.Staff(models.Reviewer))

	for _, c := range []struct {
		subject  string
		chapter  int
		language string
	}{{"ssc_phy", 2, "en"}, {"hsc_bio", 2, "bn"}} {
		chapter := chapterOf(t, client, c.subject, c.chapter)
		saved, err := jobs.GenerateDrafts{ChapterID: chapter.ID, Count: 5, Difficulty: 3, Language: c.language, UserID: &reviewer.ID}.Run(client.Context())
		if err != nil {
			t.Fatalf("%s: %v", c.subject, err)
		}
		if saved < 3 {
			t.Errorf("%s: want at least 3 checked questions, got %d", c.subject, saved)
		}

		drafts, err := model.Query[models.Question]().
			WhereEq("chapter_id", chapter.ID).WhereEq("origin", models.FromAI).
			WithQuery("options", byPosition).Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s chapter %d (%s): %d saved", c.subject, c.chapter, chapter.Name, saved)
		for _, q := range drafts {
			t.Logf("  Q: %s", q.Stem)
			for _, o := range q.Options {
				mark := " "
				if o.IsCorrect {
					mark = "✓"
				}
				t.Logf("     %s %s", mark, o.Text)
			}
		}
	}

	requests, err := model.Query[models.AIRequest]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range requests {
		status := "ok"
		if !r.OK {
			status = *r.Error
		}
		t.Logf("AI call: %s %s %s %dms %s", r.Purpose, r.Provider, r.Model, r.Millis, status)
	}
}

func byPosition(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
	return q.OrderBy("position")
}

// TestRealAIFillsBiologyPools writes a trial of pool questions with the real AI and prints each with its key, and what
// they cost, so a person can judge them.
func TestRealAIFillsBiologyPools(t *testing.T) {
	groq, gemini := os.Getenv("REAL_GROQ_KEY"), os.Getenv("REAL_GEMINI_KEY")
	if groq == "" && gemini == "" {
		t.Skip("set REAL_GROQ_KEY or REAL_GEMINI_KEY to run against the real AI")
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq, "GEMINI_API_KEY": gemini}))
	for _, o := range []struct {
		chapter int
		kind    models.QuestionType
		count   int
	}{{2, models.MCQ, 8}, {4, models.MCQ, 8}, {2, models.CQ, 2}} {
		writeAndPrint(t, client, versionedChapter(t, client, "ssc_bio", o.chapter), o.kind, o.count)
	}
}

// writeAndPrint fills one batch and prints each question with its key, and what the batch cost.
func writeAndPrint(t *testing.T, client *laraveltest.Client, chapter models.Chapter, kind models.QuestionType, count int) {
	t.Helper()
	ctx := client.Context()
	batch := models.AIBatch{ChapterID: chapter.ID, Type: kind, Count: count, Difficulty: 3, Language: "bn", Status: models.BatchQueued}
	if err := model.Create(ctx, &batch); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.FillPool{BatchID: batch.ID}).AssertSucceeded()
	batch, err := model.Query[models.AIBatch]().With("requests").Find(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	tokens := logRequests(t, batch.Requests)
	t.Logf("POOL chapter %d %s: %d of %d saved, %d tokens", chapter.Number, kind, batch.Saved, batch.Count, tokens)
	if batch.Saved == 0 {
		t.Errorf("chapter %d %s: nothing was saved", chapter.Number, kind)
	}
	questions, err := model.Query[models.Question]().WhereEq("ai_batch_id", batch.ID).WithQuery("options", byPosition).
		With("parts").OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range questions {
		t.Logf("Q%d (difficulty %d): %s", q.ID, q.Difficulty, q.Stem)
		for _, opt := range q.Options {
			mark := " "
			if opt.IsCorrect {
				mark = "✓"
			}
			t.Logf("   %s %s", mark, opt.Text)
		}
		for _, p := range q.Parts {
			t.Logf("   %d. %s\n      → %s", p.Part, p.Prompt, *p.ModelAnswer)
		}
		if q.Explanation != nil {
			t.Logf("   = %s", *q.Explanation)
		}
	}
}

// logRequests prints each AI call and returns the tokens they used together.
func logRequests(t *testing.T, requests []models.AIRequest) int {
	t.Helper()
	tokens := 0
	for _, r := range requests {
		tokens += r.Tokens
		problem := ""
		if r.Error != nil {
			problem = *r.Error
		}
		t.Logf("AI call: %s %s %s %dms %d tokens %s", r.Purpose, r.Provider, r.Model, r.Millis, r.Tokens, problem)
	}

	return tokens
}

// TestRealAIReadsTheBook only reads SSC Chemistry chapter 4, which costs nothing of Groq's limit a day.
func TestRealAIReadsTheBook(t *testing.T) {
	client := realReader(t)
	readChapter(t, client)
}

// TestRealAIWritesFromTheBook reads the same chapter, writes questions from the notes and prints them with their cost.
func TestRealAIWritesFromTheBook(t *testing.T) {
	client := realReader(t)
	chapter := readChapter(t, client)
	writeAndPrint(t, client, chapter, models.MCQ, 16)
	writeAndPrint(t, client, chapter, models.CQ, 2)
}

func realReader(t *testing.T) *laraveltest.Client {
	t.Helper()
	gemini := os.Getenv("REAL_GEMINI_KEY")
	if gemini == "" {
		t.Skip("set REAL_GEMINI_KEY to read a book with the real AI")
	}

	return tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"GROQ_API_KEY": os.Getenv("REAL_GROQ_KEY"), "GEMINI_API_KEY": gemini,
		"GEMINI_READING_MODELS": os.Getenv("GEMINI_READING_MODELS"), "BOOKS_DIR": t.TempDir(),
	}))
}

// readChapter has the real AI read SSC Chemistry chapter 4 in the textbook on Google Drive. It prints the cost and a few
// of the facts, not all the notes.
func readChapter(t *testing.T, client *laraveltest.Client) models.Chapter {
	t.Helper()
	ctx := client.Context()
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, versionedChapter(t, client, "ssc_che", 4).ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.QueueReading(ctx, chapter); err != nil {
		t.Fatal(err)
	}
	requests, err := model.Query[models.AIRequest]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("READING took %d tokens", logRequests(t, requests))
	note := noteOf(t, client, chapter)
	if note.Status != models.BatchDone {
		t.Fatalf("pages %d to %d were not read: read up to %d: %s", note.FromPage, note.ToPage, note.ReadTo, *note.Error)
	}
	t.Logf("BOOK pages %d to %d: %d letters of notes in %d topics", note.FromPage, note.ToPage, len([]rune(note.Body)), strings.Count(note.Body, "## "))
	facts := strings.FieldsFunc(note.Body, func(r rune) bool { return r == '\n' })
	for i := 0; i < len(facts); i += max(1, len(facts)/15) {
		t.Logf("NOTE %d of %d: %s", i+1, len(facts), facts[i])
	}

	return chapter
}

// TestRealAIWritesLessons has the real AI read a chapter and write its lessons, and prints the draft with its drawings,
// to judge how good they are. Google Drive does not always give out a book, and the AI is not always free, so it goes on
// to the next book until one worked.
func TestRealAIWritesLessons(t *testing.T) {
	client := realReader(t)
	ctx := client.Context()
	for _, book := range []struct {
		subject string
		chapter int
	}{{"ssc_che", 4}, {"c8_sci", 2}, {"ssc_bio", 4}, {"ssc_phy", 7}} {
		chapter := versionedChapter(t, client, book.subject, book.chapter)
		draft := models.LessonDraft{ChapterID: chapter.ID, Status: models.BatchQueued}
		if err := model.Create(ctx, &draft); err != nil {
			t.Fatal(err)
		}
		if err := jobs.QueueLessons(ctx); err != nil {
			t.Fatal(err)
		}
		var err error
		if draft, err = model.Find[models.LessonDraft](ctx, draft.ID); err != nil {
			t.Fatal(err)
		}
		if draft.Status != models.BatchDone {
			t.Logf("%s chapter %d is %s: %s", book.subject, book.chapter, draft.Status, *draft.Error)
			if err := model.Delete(ctx, &draft); err != nil {
				t.Fatal(err)
			}
			continue
		}
		requests, err := model.Query[models.AIRequest]().OrderBy("id").Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("LESSONS took %d tokens", logRequests(t, requests))
		text, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapter.ID).First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("LESSONS %q, %d drawings\nBEGIN DRAFT\n%s\nEND DRAFT", text.Lessons(), strings.Count(text.Body, "<svg"), text.Body)
		return
	}
	t.Fatal("no lessons were written")
}
