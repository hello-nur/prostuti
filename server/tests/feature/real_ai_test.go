package feature_test

import (
	"os"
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
	ctx := client.Context()
	for _, o := range []struct {
		chapter int
		kind    models.QuestionType
		count   int
	}{{1, models.MCQ, 6}, {2, models.MCQ, 6}, {4, models.MCQ, 6}, {2, models.CQ, 2}} {
		batch := models.AIBatch{ChapterID: versionedChapter(t, client, "ssc_bio", o.chapter).ID, Type: o.kind, Count: o.count, Difficulty: 3, Language: "bn", Status: models.BatchQueued}
		if err := model.Create(ctx, &batch); err != nil {
			t.Fatal(err)
		}
		client.Attempt(jobs.FillPool{BatchID: batch.ID}).AssertSucceeded()
		batch, err := model.Query[models.AIBatch]().With("requests").Find(ctx, batch.ID)
		if err != nil {
			t.Fatal(err)
		}
		tokens := 0
		for _, r := range batch.Requests {
			tokens += r.Tokens
			problem := ""
			if r.Error != nil {
				problem = *r.Error
			}
			t.Logf("AI call: %s %s %s %dms %d tokens %s", r.Purpose, r.Provider, r.Model, r.Millis, r.Tokens, problem)
		}
		t.Logf("POOL chapter %d %s: %d of %d saved, %d tokens", o.chapter, o.kind, batch.Saved, batch.Count, tokens)
		if batch.Saved == 0 {
			t.Errorf("chapter %d %s: nothing was saved", o.chapter, o.kind)
		}
		questions, err := model.Query[models.Question]().WhereEq("ai_batch_id", batch.ID).WithQuery("options", byPosition).
			With("parts", "translation").OrderBy("id").Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range questions {
			for _, v := range models.StudyVersions {
				shown := q.In(v)
				t.Logf("Q%d %s (difficulty %d): %s", q.ID, v, q.Difficulty, shown.Stem)
				for _, opt := range shown.Options {
					mark := " "
					if opt.IsCorrect {
						mark = "✓"
					}
					t.Logf("   %s %s", mark, opt.Text)
				}
				for _, p := range shown.Parts {
					t.Logf("   %d. %s\n      → %s", p.Part, p.Prompt, *p.ModelAnswer)
				}
				if shown.Explanation != nil {
					t.Logf("   = %s", *shown.Explanation)
				}
			}
		}
	}
}
