package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheAppGetsTheSyllabus(t *testing.T) {
	client := tests.New(t)

	res := client.GetJSON("/api/v1/catalog").AssertOK()
	body := res.JSON[map[string]any]()
	// The levels added in Phases 2 and 3 stay out until one of their groups is switched on; their subjects are listed.
	if len(body["levels"].([]any)) != 6 || len(body["subjects"].([]any)) != 133 {
		t.Fatalf("want 6 levels and 133 subjects, got %d and %d", len(body["levels"].([]any)), len(body["subjects"].([]any)))
	}
	res.AssertJSONPath("levels.0.slug", "ssc").AssertJSONPath("levels.0.tracks.0.subjects.0", "ssc_ban1").
		AssertJSONPath("levels.0.tracks.0.open", true).
		AssertJSONPath("levels.3.slug", "jobs").AssertJSONPath("levels.3.tracks.0.slug", "job-bcs").
		AssertJSONPath("levels.5.slug", "junior").AssertJSONPath("levels.5.tracks.0.open", true)
}

func TestTheAppGetsPublishedQuestionsWithAnswers(t *testing.T) {
	client := tests.New(t)
	hidden, err := model.Query[models.Question]().Join("subjects", "subjects.id", "=", "questions.subject_id").
		WhereEq("subjects.slug", "ssc_phy").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Question]().WhereEq("id", hidden.ID).Update(client.Context(), db.Values{"status": "hidden"}); err != nil {
		t.Fatal(err)
	}

	type reply struct {
		Questions []struct {
			ID      int64    `json:"id"`
			Subject string   `json:"subject"`
			Options []string `json:"options"`
			Answer  int      `json:"answer"`
		} `json:"questions"`
	}
	got := client.GetJSON("/api/v1/questions?subject=ssc_phy&count=50").AssertOK().JSON[reply]()
	if len(got.Questions) == 0 {
		t.Fatal("want questions")
	}
	for _, q := range got.Questions {
		if q.ID == hidden.ID {
			t.Fatal("a hidden question was sent to the app")
		}
		if q.Subject != "ssc_phy" || len(q.Options) != 4 || q.Answer < 0 || q.Answer > 3 {
			t.Fatalf("bad question %+v", q)
		}
	}

	one := client.GetJSON("/api/v1/questions?subject=ssc_phy&chapter=1&count=3").AssertOK().JSON[reply]()
	if len(one.Questions) > 3 {
		t.Fatalf("want at most 3, got %d", len(one.Questions))
	}
	client.GetJSON("/api/v1/questions?count=3").AssertBadRequest()
	client.GetJSON("/api/v1/questions?subject=nope").AssertNotFound()
}

func TestTheAppReportsQuestions(t *testing.T) {
	client := tests.New(t)
	q, err := model.Query[models.Question]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/v1/reports", map[string]any{"question_id": q.ID, "reason": "typo"}).AssertCreated()
	client.PostJSON("/api/v1/reports", map[string]any{"question_id": q.ID, "reason": "rude"}).AssertUnprocessable()
	client.AssertDatabaseHas("reports", db.Values{"question_id": q.ID, "reason": "typo", "user_id": nil})
}
