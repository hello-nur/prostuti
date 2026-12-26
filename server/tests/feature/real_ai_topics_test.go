package feature_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/ai"
	"app/jobs"
	"app/models"
	"app/tests"
)

// TestRealAIReadsBoardPapers looks up a few real board papers on the web and prints the topics it noted.
func TestRealAIReadsBoardPapers(t *testing.T) {
	groq := os.Getenv("REAL_GROQ_KEY")
	if groq == "" {
		t.Skip("set REAL_GROQ_KEY to run against the real AI")
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq}))
	read := 0
	for _, want := range []models.AskedPaper{
		{Exam: "SSC", Board: "Dhaka", Year: 2024}, {Exam: "SSC", Board: "Rajshahi", Year: 2024}, {Exam: "SSC", Board: "Dhaka", Year: 2025},
	} {
		for _, slug := range []string{"ban", "ssc_phy"} {
			subject, err := model.Query[models.Subject]().WhereEq("slug", slug).First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			paper := want
			paper.SubjectID, paper.Status, paper.TriedAt = subject.ID, models.BatchQueued, time.Now()
			if err := model.Create(client.Context(), &paper); err != nil {
				t.Fatal(err)
			}
			started := time.Now()
			if err := (jobs.ReadPaper{PaperID: paper.ID}).Handle(client.Context()); err != nil {
				t.Fatal(err)
			}
			if err := model.Refresh(client.Context(), &paper); err != nil {
				t.Fatal(err)
			}
			took := time.Since(started).Round(time.Second)
			if paper.Status != models.BatchDone {
				t.Logf("%s %s %d: not read in %s: %s", slug, paper.Board, paper.Year, took, *paper.Error)
				if !strings.HasPrefix(*paper.Error, ai.ErrNoPaper.Error()) {
					t.Errorf("want a paper or none found, got: %s", *paper.Error)
				}
				continue
			}
			read++
			t.Logf("%s %s %d in %s: %s %s", slug, paper.Board, paper.Year, took, *paper.Title, *paper.URL)
			topics, err := model.Query[models.AskedTopic]().WhereRaw("id in (select asked_topic_id from asked_paper_topics where asked_paper_id = ?)", paper.ID).
				OrderBy("chapter_id").Get(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			for _, topic := range topics {
				t.Logf("  chapter %d: %s", topic.ChapterID, topic.Name)
			}
		}
	}
	if read == 0 {
		t.Error("want at least one paper read")
	}
}
