package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// onTrack moves a student to another group and returns them reloaded.
func onTrack(t *testing.T, client *laraveltest.Client, student models.User, level, track string) models.User {
	t.Helper()
	if _, err := db.Table("students").WhereEq("user_id", student.ID).Update(client.Context(), db.Values{"level": level, "track": track}); err != nil {
		t.Fatal(err)
	}
	user, err := model.Query[models.User]().With("student").Find(client.Context(), student.ID)
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func TestOAndALevelTracksAndTheDUEnglishVersionStartHidden(t *testing.T) {
	client := tests.New(t)
	for _, slug := range []string{"o-level-cambridge", "o-level-edexcel", "a-level-cambridge", "a-level-edexcel", "du-science-english"} {
		client.AssertDatabaseHas("tracks", db.Values{"slug": slug, "active": false})
	}
	client.AssertDatabaseHas("mock_templates", db.Values{"slug": "du-science-english"})
	_, subjects := trackWithSubjects(t, client, "du-science-english")
	if len(subjects) != 5 || !slices.Contains(subjects, "al_phy") || !slices.Contains(subjects, "eng") {
		t.Fatalf("DU English version subjects = %v", subjects)
	}
}

func TestStructuredPastPaperQuestionsCarryMarksPerPartAndAreMarkedPartByPart(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	shareSiteAI(t, client)
	ctx := client.Context()
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	student := client.Create(factories.Student)
	student = onTrack(t, client, student, "o-a-level", "o-level-cambridge")
	chapter := chapterOf(t, client, "ol_phy", 1)

	form := url.Values{
		"type": {"structured"}, "subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)},
		"stem":       {"A ball is dropped from a height of 20 m. Take g = 10 m/s²."},
		"difficulty": {"3"}, "status": {"published"},
		"sources[0][exam]": {"Cambridge O Level"}, "sources[0][year]": {"2023"}, "sources[0][unit]": {"Paper 2"},
	}
	for i, p := range []struct {
		prompt string
		marks  int
	}{{"State what is meant by acceleration.", 1}, {"Calculate the time to reach the ground.", 3}, {"Sketch and explain the speed–time graph.", 5}} {
		form.Set(fmt.Sprintf("parts[%d][prompt]", i), p.prompt)
		form.Set(fmt.Sprintf("parts[%d][model_answer]", i), "Model: "+p.prompt)
		form.Set(fmt.Sprintf("parts[%d][marks]", i), fmt.Sprint(p.marks))
	}

	// Marks outside 1 to 20 are refused, and so is a question with no parts.
	tooMany := url.Values{}
	for k, v := range form {
		tooMany[k] = v
	}
	tooMany.Set("parts[2][marks]", "25")
	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", tooMany).AssertRedirectBackWithErrors("stem")
	none := url.Values{"type": {"structured"}, "subject_id": form["subject_id"], "chapter_id": form["chapter_id"], "stem": {"Only a stem"}, "difficulty": {"3"}, "status": {"draft"}}
	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", none).AssertRedirectBackWithErrors("parts")

	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", form).AssertRedirectContains("/admin/questions/")
	q, err := model.Query[models.Question]().With("parts").WhereEq("type", models.Structured).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Parts) != 3 || q.Parts[0].Part != 1 || q.Parts[2].Marks != 5 {
		t.Fatalf("parts = %+v", q.Parts)
	}

	client.ActingAs(&student).Get("/creative").AssertOK().AssertInertia("Creative/Index").
		AssertProp("questions.total", 1).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("questions.data.0.parts", 3).
				Equals("questions.data.0.type", "structured").
				Equals("questions.data.0.parts.0.label", "a").
				Equals("questions.data.0.parts.2.marks", 5.0).
				Etc()
		})

	fake := httpclienttest.New(client).Respond("api.groq.com/*", cqMarks(
		`{"part":1,"read":"Rate of change of velocity","marks":1,"missing":"","feedback":"Correct."}`,
		`{"part":3,"read":"A straight line","marks":9,"missing":"","feedback":"Good."}`,
	))
	client.ActingAs(&student).Upload(fmt.Sprintf("/creative/%d/answers", q.ID),
		url.Values{"answer_1": {"Rate of change of velocity."}, "answer_3": {"A straight line through the origin."}}).
		AssertRedirectContains("/cq-answers/")
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := string(r.Body)
		return strings.Contains(body, `\"label\":\"a\"`) && strings.Contains(body, "Sketch and explain")
	})
	answer, err := model.Query[models.CQAnswer]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil || answer.Status != models.CQMarked {
		t.Fatalf("want a marked answer, got %+v (%v)", answer, err)
	}
	// Part (c) is worth 5, so a mark of 9 is cut to 5.
	client.ActingAs(&student).Get(fmt.Sprintf("/cq-answers/%d", answer.ID)).AssertOK().AssertProp("total", 6).AssertProp("max", 9)
}
