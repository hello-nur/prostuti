package feature_test

import (
	"errors"
	"os"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
	"app/tests"
)

// TestRealAIReadsBoardPapers looks up two real board papers on the web and prints how the AI read them, what that took of
// the key's 200,000 tokens a day, and the topics it noted.
func TestRealAIReadsBoardPapers(t *testing.T) {
	groq := os.Getenv("REAL_GROQ_KEY")
	if groq == "" {
		t.Skip("set REAL_GROQ_KEY to run against the real AI")
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq}))
	site, err := services.AI(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	read := 0
	for _, slug := range []string{"ban", "ssc_phy"} {
		subject, err := model.Query[models.Subject]().WhereEq("slug", slug).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		_, chapters, err := actions.PaperChapters(client.Context(), subject.ID)
		if err != nil {
			t.Fatal(err)
		}
		started := time.Now()
		found, err := site.ReadPaper(client.Context(), ai.PaperBrief{
			Exam: "SSC", Subject: subject.NameEn, SubjectBn: subject.NameBn, Board: "Dhaka", Year: 2024, Chapters: chapters,
		})
		t.Logf("%s in %s, %d tokens: %d topics from %s %s, error %v", slug, time.Since(started).Round(time.Second), found.Tokens, len(found.Topics), found.Title, found.URL, err)
		for _, step := range found.Steps {
			t.Logf("  step %s", step)
		}
		if err != nil {
			if !errors.Is(err, ai.ErrNoPaper) {
				t.Errorf("want a paper or none found, got: %s", err)
			}
			continue
		}
		read++
		for _, topic := range found.Topics {
			t.Logf("  chapter %d: %s", topic.Chapter, topic.Topic)
		}
	}
	if read == 0 {
		t.Error("want at least one paper read")
	}
}
