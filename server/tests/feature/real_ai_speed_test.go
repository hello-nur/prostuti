package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

// TestRealAISpeed times what a student waits for: AI sets of three sizes and a tutor chat that refers back to a long
// answer. It prints everything, so a person can judge the questions and compare runs.
func TestRealAISpeed(t *testing.T) {
	groq := os.Getenv("REAL_GROQ_KEY")
	if groq == "" {
		t.Skip("set REAL_GROQ_KEY to run against the real AI")
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq, "GEMINI_API_KEY": os.Getenv("REAL_GEMINI_KEY")}))
	student := client.Create(factories.Student)
	ctx := client.Context()
	key := crypt.NewEncrypted(groq)
	if err := model.Create(ctx, &models.AIKey{UserID: student.ID, GroqKey: &key}); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		subject                    string
		chapter, count, difficulty int
		language                   string
	}{{"ban", 1, 20, 3, "bn"}, {"ssc_phy", 2, 5, 5, "bn"}, {"ssc_che", 3, 10, 1, "en"}} {
		attempt, err := actions.StartAIPractice(ctx, &student, actions.AIPracticeRequest{
			ChapterIDs: []int64{chapterOf(t, client, c.subject, c.chapter).ID}, Count: c.count, Difficulty: c.difficulty, Language: c.language,
		})
		if err != nil {
			t.Fatal(err)
		}
		jobs.SetWriters = 1
		started := time.Now()
		client.Attempt(jobs.PrepareAIPractice{AttemptID: attempt.ID})
		took := time.Since(started)
		done, err := model.Find[models.Attempt](ctx, attempt.ID)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("SET %s difficulty %d: %d of %d questions in %.1fs, status %s", c.subject, c.difficulty, done.Total, c.count, took.Seconds(), *done.AIStatus)
		answers, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).With("question.options").OrderBy("position").Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range answers {
			t.Logf("  %d. %s", a.Position+1, a.Question.Stem)
			for _, o := range a.Question.Options {
				if o.IsCorrect {
					t.Logf("     = %s", o.Text)
				}
			}
			if a.Question.Explanation != nil {
				t.Logf("     why: %s", *a.Question.Explanation)
			}
		}
	}

	// How the examiner judges very hard questions, which a set shows only as a count.
	site, err := services.AI(ctx)
	if err != nil {
		t.Fatal(err)
	}
	hard := ai.Brief{Subject: "Physics", Level: "SSC (Class 9-10)", Chapter: "Motion (গতি)", Count: 5, Difficulty: 5, Language: "bn", UserID: &student.ID}
	drafts, err := site.Write(ctx, hard)
	if err != nil {
		t.Logf("WRITE failed: %v", err)
	}
	verdicts, err := site.Solve(ctx, hard, drafts)
	t.Logf("SOLVE %+v, error %v", verdicts, err)
	for i, d := range drafts {
		t.Logf("  %d. %s %q answer %d: %s", i, d.Question, d.Options, d.Answer, d.Explanation)
	}

	as := client.ActingAs(&student).From("/tutor")
	as.Post("/tutor/chats", url.Values{"subject": {"ssc_phy"}, "topic": {"গতি"}}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)
	for _, ask := range []string{"গতি অধ্যায় থেকে আমাকে ২৫টি ছোট প্রশ্ন দাও, উত্তর ছাড়া", "এই ২৫টি প্রশ্নের উত্তর দাও"} {
		started := time.Now()
		as.Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {ask}})
		t.Logf("TUTOR %q took %.1fs", ask, time.Since(started).Seconds())
	}
	messages, err := model.Query[models.TutorMessage]().WhereEq("chat_id", chat.ID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range messages {
		t.Logf("%s:\n%s", strings.ToUpper(m.Role), m.Content)
	}

	photo, err := os.ReadFile("testdata/question.png")
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	snap, err := site.ExplainSnap(ctx, "SSC Science", "bn", nil, ai.Image{MIME: "image/png", Data: photo}, &student.ID)
	t.Logf("PHOTO took %.1fs, error %v\nread: %s\nanswer: %s\n%d similar", time.Since(started).Seconds(), err, snap.Read, snap.Answer, len(snap.Similar))

	requests, err := model.Query[models.AIRequest]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range requests {
		problem := "ok"
		if r.Error != nil {
			problem = *r.Error
		}
		t.Logf("AI call: %s %s %s %dms %d tokens %s", r.Purpose, r.Provider, r.Model, r.Millis, r.Tokens, problem)
	}
}
