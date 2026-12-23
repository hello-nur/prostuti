package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/lang"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestStaffFillAndLimitIELTSPractice(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	ctx := client.Context()
	student := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))

	// With no questions the student pages say so kindly instead of offering a test that cannot start.
	if _, err := model.Query[models.Question]().WhereIn("type", []models.QuestionType{models.Writing, models.Speaking}).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/ielts/speaking").AssertOK().AssertProp("closed", lang.In(lang.Bangla, actions.ErrSpeakingNoPrompts.Error()))
	client.ActingAs(&student).Get("/ielts/writing").AssertOK().AssertProp("prompts", []any{})

	client.ActingAs(&support).Get("/admin/ielts").AssertForbidden()
	client.ActingAs(&support).From("/admin").Post("/admin/ielts/starters", url.Values{}).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/ielts").AssertOK().AssertInertia("Admin/IELTS").
		AssertProp("parts.0.type", "writing").AssertProp("parts.0.published", 0).AssertProp("parts.4.number", 3)

	// Loading the starters twice adds them once.
	for range 2 {
		client.ActingAs(&admin).From("/admin/ielts").Post("/admin/ielts/starters", url.Values{}).AssertRedirectBackWithoutErrors()
	}
	client.ActingAs(&admin).Get("/admin/ielts").AssertProp("parts.0.published", 2).AssertProp("parts.1.published", 3).
		AssertProp("parts.2.published", 6).AssertProp("parts.3.published", 3).AssertProp("parts.4.published", 5)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "ielts.starters_loaded", "user_id": admin.ID})
	client.ActingAs(&student).Get("/ielts/speaking").AssertOK().AssertProp("closed", "")

	// A link from a part opens the editor with its type, subject and chapter filled in.
	speaking := chapterOf(t, client, "ielts_speaking", 2)
	client.ActingAs(&admin).Get("/admin/questions/create?type=speaking&subject_id="+id(speaking.SubjectID)+"&chapter_id="+id(speaking.ID)).
		AssertOK().AssertProp("start.type", "speaking").AssertProp("start.chapter_id", speaking.ID)

	form := url.Values{"ielts_per_day": {"4"}, "speaking_per_day": {"2"}, "speaking_seconds": {"10"}, "transcribe_model": {"whisper-large-v3"}, "ielts_for_all": {"false"}}
	// Content managers fill the parts; only staff who may change AI limits set these.
	client.ActingAs(&manager).Get("/admin/ielts").AssertOK().AssertProp("can.limits", false)
	client.ActingAs(&manager).From("/admin/ielts").Put("/admin/ielts", form).AssertForbidden()
	client.ActingAs(&admin).From("/admin/ielts").Put("/admin/ielts", form).AssertRedirectBackWithErrors("speaking_seconds")
	form.Set("speaking_seconds", "120")
	client.ActingAs(&admin).From("/admin/ielts").Put("/admin/ielts", form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.ielts_updated", "user_id": admin.ID})
	cfg, err := settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IELTSPerDay != 4 || cfg.SpeakingPerDay != 2 || cfg.SpeakingSeconds != 120 || cfg.IELTSForAll {
		t.Fatalf("IELTS settings = %+v", cfg)
	}
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("ieltsForAll", false)
	client.ActingAs(&admin).Get("/admin/menu").AssertOK().AssertInertia("Admin/Menu")
}
