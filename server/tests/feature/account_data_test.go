package feature_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStudentsDownloadTheirProfileTestsAnswersAndXP(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC))
	chapter := chapterOf(t, client, "ssc_phy", 3)
	topicWithQuestions(t, client, chapter, "Work", 10)
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	practiseChapter(t, client, &student, chapter, 5, true)
	practiseChapter(t, client, &other, chapter, 5, false)

	client.Get("/account/export").AssertRedirect("/login")

	client.ActingAs(&student).Get("/account/export").AssertOK().
		AssertDownload("prostuti-data-2026-12-20.json").
		AssertHeaderContains("Content-Type", "application/json").
		AssertJSONPath("profile.name", student.Name).
		AssertJSONPath("profile.track", "ssc-science").
		AssertJSONCount("attempts", 1).
		AssertJSONPath("attempts.0.mode", "practice").
		AssertJSONCount("attempts.0.answers", 5).
		AssertJSONPath("attempts.0.answers.0.is_correct", true).
		AssertJSONPathWhere("attempts.0.answers.0.question", func(q string) bool { return q != "" }).
		AssertJSONPathWhere("attempts.0.answers.0.chosen", func(c string) bool { return c != "" }).
		AssertJSONPath("xp.0.kind", models.XPCorrect).
		AssertJSONPathWhere("xp", func(xp []any) bool { return len(xp) >= 3 })
}

func TestDeletedAccountsGoAfterTheUndoPeriod(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC)
	client.TravelTo(start)
	chapter := chapterOf(t, client, "ssc_phy", 3)
	topicWithQuestions(t, client, chapter, "Work", 10)
	student := client.Create(factories.Student)
	practiseChapter(t, client, &student, chapter, 5, true)
	attempt := latestAttempt(t, client, student.ID)
	question := firstAnswerQuestion(t, client, attempt.ID)
	client.ActingAs(&student).From("/profile").Post("/reports", url.Values{
		"question_id": {id(question)}, "reason": {"wrong_answer"},
	})

	client.ActingAs(&student).From("/profile").Post("/account/deletion", url.Values{}).AssertRedirect("/profile")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "account.deletion_requested", "subject_id": student.ID})
	student = reloadUser(t, client, student.ID)
	if student.DeleteRequestedAt == nil {
		t.Fatal("deletion was not recorded")
	}
	client.ActingAs(&student).Get("/profile").AssertOK().
		AssertProp("account.deletes_on", start.Add(7*24*time.Hour).Format(time.RFC3339Nano)).
		AssertProp("account.can_delete", true)

	// Still inside the week: nothing goes.
	client.TravelTo(start.Add(6*24*time.Hour + 23*time.Hour))
	if err := actions.DeleteRequestedAccounts(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": student.ID})

	client.TravelTo(start.Add(7*24*time.Hour + time.Minute))
	if err := actions.DeleteRequestedAccounts(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("users", db.Values{"id": student.ID})
	client.AssertDatabaseMissing("attempts", db.Values{"user_id": student.ID})
	client.AssertDatabaseMissing("xp_events", db.Values{"user_id": student.ID})
	client.AssertDatabaseMissing("students", db.Values{"user_id": student.ID})
	// The report stays so reviewers can still fix the question, without the student's name.
	client.AssertDatabaseHas("reports", db.Values{"question_id": question, "user_id": nil})
}

func TestStudentsCanUndoADeletionAndStaffCannotDeleteThemselves(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC)
	client.TravelTo(start)
	student := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)

	client.ActingAs(&student).From("/profile").Post("/account/deletion", url.Values{}).AssertRedirect("/profile")
	client.TravelTo(start.Add(3 * 24 * time.Hour))
	student = reloadUser(t, client, student.ID)
	client.ActingAs(&student).From("/profile").Delete("/account/deletion").AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "delete_requested_at": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "account.deletion_cancelled", "subject_id": student.ID})

	client.TravelTo(start.Add(30 * 24 * time.Hour))
	if err := actions.DeleteRequestedAccounts(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": student.ID})

	client.ActingAs(&admin).From("/profile").Post("/account/deletion", url.Values{}).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "delete_requested_at": nil})
	client.ActingAs(&admin).Get("/profile").AssertOK().AssertProp("account.can_delete", false)

	// Even if a staff account were marked, the job leaves it.
	if _, err := db.Exec(client.Context(), `update users set delete_requested_at = ? where id = ?`, start, admin.ID); err != nil {
		t.Fatal(err)
	}
	if err := actions.DeleteRequestedAccounts(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID})
}

func TestAdminsSetTheUndoPeriod(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC)
	client.TravelTo(start)
	admin := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)

	client.ActingAs(&admin).Get("/admin/settings").AssertOK().AssertProp("settings.delete_after_days", 7)
	form := settingsForm(map[string]string{"delete_after_days": "3"})
	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", form).AssertRedirectBackWithoutErrors()

	client.ActingAs(&student).From("/profile").Post("/account/deletion", url.Values{})
	client.TravelTo(start.Add(3*24*time.Hour + time.Minute))
	if err := actions.DeleteRequestedAccounts(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("users", db.Values{"id": student.ID})
}

func reloadUser(t *testing.T, client interface{ Context() context.Context }, userID int64) models.User {
	t.Helper()
	u, err := model.Query[models.User]().With("student").Find(client.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}

	return u
}

func firstAnswerQuestion(t *testing.T, client interface{ Context() context.Context }, attemptID int64) int64 {
	t.Helper()
	a, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attemptID).OrderBy("position").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return a.QuestionID
}
