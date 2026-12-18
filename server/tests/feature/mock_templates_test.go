package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var bcsWeights = map[string]int{
	"job_ban": 30, "job_eng": 30, "job_bd": 25, "job_int": 25, "job_geo": 10,
	"job_sci": 15, "job_ict": 15, "job_math": 20, "job_mental": 15, "job_ethics": 15,
}

func bcsTemplate(t *testing.T, client *laraveltest.Client) models.MockTemplate {
	t.Helper()
	tpl, err := model.Query[models.MockTemplate]().WhereEq("slug", "bcs-50-preliminary").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return tpl
}

// fillSubject publishes MCQs in the subject until it has at least n.
func fillSubject(t *testing.T, client *laraveltest.Client, slug string, n int) {
	t.Helper()
	ctx := client.Context()
	chapter := chapterOf(t, client, slug, 1)
	have, err := actions.PublishedMCQs().WhereEq("subject_id", chapter.SubjectID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := have; i < n; i++ {
		_, err := actions.CreateQuestion(ctx, actions.QuestionInput{
			Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: fmt.Sprintf("%s question %d?", slug, i),
			Options: []string{"a", "b", "c", "d"}, Difficulty: 3, Status: models.Published, Origin: models.FromManual,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func bcsStudent(client *laraveltest.Client) models.User {
	return client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track = new("jobs"), new("job-bcs")
	})))
}

func perSubject(t *testing.T, client *laraveltest.Client, attemptID int64) map[string]int {
	t.Helper()
	rows, err := db.Select[struct {
		Slug string `db:"slug"`
		N    int    `db:"n"`
	}](client.Context(), `select s.slug, cast(count(*) as integer) as n from attempt_answers aa
		join questions q on q.id = aa.question_id join subjects s on s.id = q.subject_id
		where aa.attempt_id = ? group by s.slug`, attemptID)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, r := range rows {
		out[r.Slug] = r.N
	}

	return out
}

func TestABCSMockHasExactlyTheWeightedCounts(t *testing.T) {
	client := tests.New(t)
	for slug, n := range bcsWeights {
		fillSubject(t, client, slug, n+5)
	}
	student := bcsStudent(client)
	tpl := bcsTemplate(t, client)
	if tpl.Total() != 200 || tpl.DurationMinutes != 120 || tpl.NegativeMark != 0.5 {
		t.Fatalf("want 200 questions in 2 hours with −0.5, got %d, %d, %v", tpl.Total(), tpl.DurationMinutes, tpl.NegativeMark)
	}

	client.ActingAs(&student).Get("/tests/new").AssertOK().AssertProp("templates.0.id", tpl.ID)
	client.ActingAs(&student).Post("/tests", url.Values{"template_id": {id(tpl.ID)}})
	attempt := latestAttempt(t, client, student.ID)
	if attempt.Mode != models.Mock || attempt.Total != 200 || attempt.NegativeMark != 0.5 || attempt.DurationSeconds == nil || *attempt.DurationSeconds != 7200 {
		t.Fatalf("want a 200-question, 2-hour mock with −0.5, got %+v", attempt)
	}
	got := perSubject(t, client, attempt.ID)
	for slug, n := range bcsWeights {
		if got[slug] != n {
			t.Fatalf("%s: want %d questions, got %d", slug, n, got[slug])
		}
	}

	// The app sees the template as a preset and starts the same mock through the API.
	app := tokenBrowser(t, client, &student)
	app.GetJSON("/api/v1/catalog").AssertOK().
		AssertJSONPath("mock_templates.0.track", "job-bcs").
		AssertJSONPath("mock_templates.0.total", float64(200)).
		AssertJSONPath("mock_templates.0.parts.0.subject", "job_ban").
		AssertJSONPath("mock_templates.0.parts.0.count", float64(30))
	app.PostJSON("/api/v1/attempts", map[string]int64{"template_id": tpl.ID}).AssertCreated().AssertJSONPath("attempt.total", float64(200))
}

func TestTemplateEditsApplyToNewMocksOnly(t *testing.T) {
	client := tests.New(t)
	fillSubject(t, client, "job_ban", 40)
	fillSubject(t, client, "job_eng", 40)
	student := bcsStudent(client)
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	bangla, english := subject(t, client, "job_ban"), subject(t, client, "job_eng")
	track := trackOf(t, client, "job-bcs")

	form := url.Values{
		"track_id": {id(track.ID)}, "name_en": {"Language sprint"}, "name_bn": {"ভাষা স্প্রিন্ট"}, "duration_minutes": {"20"},
		"negative_mark": {"0.5"}, "active": {"true"},
		"distribution[0][subject_id]": {id(bangla.ID)}, "distribution[0][count]": {"10"},
		"distribution[1][subject_id]": {id(english.ID)}, "distribution[1][count]": {"5"},
	}
	client.ActingAs(&manager).From("/admin/mock-templates").Post("/admin/mock-templates", form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "mock_template.created"})
	tpl, err := model.Query[models.MockTemplate]().WhereEq("name_en", "Language sprint").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&student).Post("/tests", url.Values{"template_id": {id(tpl.ID)}})
	before := latestAttempt(t, client, student.ID)
	if before.Total != 15 {
		t.Fatalf("want 15 questions, got %d", before.Total)
	}

	form.Set("distribution[0][count]", "3")
	client.ActingAs(&manager).From("/admin/mock-templates").Put(fmt.Sprintf("/admin/mock-templates/%d", tpl.ID), form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "mock_template.updated", "subject_id": tpl.ID})

	client.ActingAs(&student).Post("/tests", url.Values{"template_id": {id(tpl.ID)}})
	after := latestAttempt(t, client, student.ID)
	if after.ID == before.ID || after.Total != 8 {
		t.Fatalf("want a new 8-question test, got %+v", after)
	}
	if got := perSubject(t, client, before.ID); got["job_ban"] != 10 || got["job_eng"] != 5 {
		t.Fatalf("the earlier test must keep its questions, got %v", got)
	}
	client.AssertDatabaseCount("attempt_answers", 23)

	// Switched-off templates and templates for another group cannot be started.
	form.Set("active", "false")
	client.ActingAs(&manager).From("/admin/mock-templates").Put(fmt.Sprintf("/admin/mock-templates/%d", tpl.ID), form).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).From("/tests/new").Post("/tests", url.Values{"template_id": {id(tpl.ID)}}).AssertRedirectBackWithErrors("template_id")
	ssc := client.Create(factories.Student)
	client.ActingAs(&ssc).From("/tests/new").Post("/tests", url.Values{"template_id": {id(bcsTemplate(t, client).ID)}}).AssertRedirectBackWithErrors("template_id")
}

func TestMockTemplatesNeedSyllabusEditAndValidCounts(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	bangla := subject(t, client, "job_ban")

	client.ActingAs(&reviewer).Get("/admin/mock-templates").AssertForbidden()
	client.ActingAs(&manager).Get("/admin/mock-templates").AssertOK().AssertInertia("Admin/MockTemplates").
		AssertProp("templates.0.slug", "bcs-50-preliminary")

	bad := url.Values{
		"name_en": {"Empty"}, "name_bn": {"খালি"}, "duration_minutes": {"20"},
		"distribution[0][subject_id]": {id(bangla.ID)}, "distribution[0][count]": {"0"},
	}
	client.ActingAs(&manager).From("/admin/mock-templates").Post("/admin/mock-templates", bad).AssertRedirectBackWithErrors("distribution")
	bad.Set("distribution[0][count]", "10")
	bad.Set("distribution[1][subject_id]", id(bangla.ID))
	bad.Set("distribution[1][count]", "5")
	client.ActingAs(&manager).From("/admin/mock-templates").Post("/admin/mock-templates", bad).AssertRedirectBackWithErrors("distribution")
}
