package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// freeStudyChanges sets how many times a student may change their group without an admin, counted over a year.
func freeStudyChanges(t *testing.T, client *laraveltest.Client, n int) {
	t.Helper()
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg.StudyChangeFreeLimit = n
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
}

func latestChange(t *testing.T, client *laraveltest.Client, userID int64) models.StudentProfileChange {
	t.Helper()
	change, err := model.Query[models.StudentProfileChange]().WhereEq("user_id", userID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return change
}

func TestStudentsChangeTheirGroupThemselvesUntilTheFreeChangesRunOut(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 2)
	student := client.Create(factories.Student)
	as := client.ActingAs(&student).From("/profile")

	as.Get("/profile").AssertOK().AssertProp("studyRules.free_limit", 2).AssertProp("studyRules.left", 2)

	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"hsc-science"}}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "level": "hsc", "track": "hsc-science"})
	client.AssertDatabaseHas("student_profile_changes", db.Values{"user_id": student.ID, "to_track": "hsc-science", "status": "applied"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "student.profile_changed", "user_id": student.ID})

	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"ssc-science"}}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science"})

	// Free changes are used up: the next one needs a reason and waits for an admin.
	as.Get("/profile").AssertOK().AssertProp("studyRules.used", 2).AssertProp("studyRules.left", 0)
	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"hsc-science"}}).AssertRedirectBackWithErrors("reason")
	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"hsc-science"}, "reason": {"My school moved me to HSC."}}).
		AssertRedirect("/profile")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science"})
	as.Get("/profile").AssertOK().AssertProp("studyChange.status", "pending").AssertProp("auth.user.track", "ssc-science")

	// Other details still save straight away while the request waits.
	as.Put("/profile", url.Values{"name": {"Student Two"}, "track": {"ssc-science"}, "district": {"Dhaka"}}).
		AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science", "district": "Dhaka"})
}

func TestFreeChangesFromBeforeThePeriodDoNotCount(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 1)
	student := client.Create(factories.Student)
	old := time.Now().AddDate(-2, 0, 0)
	if err := db.Table("student_profile_changes").Insert(client.Context(), db.Values{
		"user_id": student.ID, "from_track": "hsc-science", "to_track": "ssc-science", "reason": "", "status": "applied",
		"created_at": old, "updated_at": old,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&student).From("/profile").Put("/profile", url.Values{"name": {"Student"}, "track": {"hsc-science"}}).
		AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "hsc-science"})
}

func TestStaffChangeTheirGroupStraightAway(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 0)
	admin := client.Create(factories.Staff(models.Admin))
	as := client.ActingAs(&admin).From("/profile")
	as.Put("/profile", url.Values{"name": {"Admin"}, "track": {"ssc-science"}}).AssertRedirect("/dashboard")

	as.Put("/profile", url.Values{"name": {"Admin"}, "track": {"hsc-science"}}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": admin.ID, "track": "hsc-science"})
	client.AssertDatabaseCount("student_profile_changes", 0)
	as.Get("/profile").AssertOK().AssertProp("studyRules.staff", true)
}

func TestAdminsApproveARequestAndTheStudentIsTold(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 0)
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	as := client.ActingAs(&student).From("/profile")

	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"hsc-science"}}).AssertRedirectBackWithErrors("reason")
	as.Put("/profile", url.Values{
		"name": {"Student"}, "track": {"hsc-science"}, "reason": {"I changed schools and need the HSC subjects."},
	}).AssertRedirect("/profile")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science"})
	change := latestChange(t, client, student.ID)
	if change.Status != models.StudentProfileChangePending {
		t.Fatalf("want pending request, got %q", change.Status)
	}

	client.ActingAs(&admin).Get("/admin/student-profile-changes").
		AssertOK().
		AssertInertia("Admin/StudentProfileChanges").
		AssertProp("requests.total", 1).
		AssertProp("requests.data.0.user.name", "Student").
		AssertProp("freeLimit", 0)
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/student-profile-changes/%d", change.ID), url.Values{
		"status": {"approved"},
	}).AssertRedirect("/admin/student-profile-changes")

	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "level": "hsc", "track": "hsc-science"})
	client.AssertDatabaseHas("student_profile_changes", db.Values{"id": change.ID, "status": "approved"})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "kind": "account", "title_en": "Study change approved"})
}

func TestStudentsFillInABlankClassWithoutApproval(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 0)
	student := client.Create(factories.Student)
	as := client.ActingAs(&student).From("/profile")

	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"ssc-science"}, "class_no": {"9"}}).
		AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science", "class_no": 9})
	client.AssertDatabaseCount("student_profile_changes", 0)

	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"ssc-science"}, "class_no": {"10"}}).
		AssertRedirectBackWithErrors("reason")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "class_no": 9})
}

func TestPendingStudyChangeBlocksDuplicatesAndRejectionKeepsTheCurrentGroup(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 0)
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	as := client.ActingAs(&student).From("/profile")

	as.Put("/profile", url.Values{
		"name": {"Student"}, "track": {"hsc-science"}, "reason": {"I need the HSC curriculum."},
	}).AssertRedirect("/profile")
	as.Put("/profile", url.Values{
		"name": {"Student"}, "track": {"bcs-preli"}, "reason": {"I changed my exam plan."},
	}).AssertRedirectBackWithErrors("track")

	change := latestChange(t, client, student.ID)
	adminRequest := fmt.Sprintf("/admin/student-profile-changes/%d", change.ID)
	client.ActingAs(&admin).From(adminRequest).Put(adminRequest, url.Values{
		"status": {"rejected"},
	}).AssertRedirectBackWithErrors("review_note")

	client.ActingAs(&admin).Put(adminRequest, url.Values{
		"status": {"rejected"}, "review_note": {"Please submit your school document first."},
	}).AssertRedirect("/admin/student-profile-changes")

	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science"})
	client.AssertDatabaseHas("student_profile_changes", db.Values{"id": change.ID, "status": "rejected"})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "title_en": "Study change not approved"})
	client.ActingAs(&student).Get("/profile").
		AssertOK().
		AssertProp("studyChange.status", "rejected").
		AssertProp("studyChange.review_note", "Please submit your school document first.")
}

func TestStudentsCancelARequestAndAskForAnother(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 0)
	student := client.Create(factories.Student)
	as := client.ActingAs(&student).From("/profile")

	as.Delete("/profile/study-change").AssertRedirectBackWithErrors("track")
	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"hsc-science"}, "reason": {"Wrong pick."}}).
		AssertRedirect("/profile")
	as.Delete("/profile/study-change").AssertRedirect("/profile")
	client.AssertDatabaseHas("student_profile_changes", db.Values{"user_id": student.ID, "status": "cancelled"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "student.profile_change_cancelled", "user_id": student.ID})
	as.Get("/profile").AssertOK().AssertProp("studyChange", nil)

	as.Put("/profile", url.Values{"name": {"Student"}, "track": {"hsc-business"}, "reason": {"I moved to the business group."}}).
		AssertRedirect("/profile")
	client.AssertDatabaseHas("student_profile_changes", db.Values{"user_id": student.ID, "to_track": "hsc-business", "status": "pending"})
}

func TestAdminsSetTheFreeStudyChanges(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	as := client.ActingAs(&admin).From("/admin/settings")

	as.Get("/admin/settings").AssertOK().
		AssertProp("settings.study_change_free_limit", 5).
		AssertProp("settings.study_change_window_days", 365)
	as.Put("/admin/settings", settingsForm(map[string]string{"study_change_free_limit": "51"})).
		AssertRedirectBackWithErrors("study_change_free_limit")
	as.Put("/admin/settings", settingsForm(map[string]string{"study_change_free_limit": "3", "study_change_window_days": "180"})).
		AssertRedirectBackWithoutErrors()

	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.StudyChangeFreeLimit != 3 || cfg.StudyChangeWindowDays != 180 {
		t.Fatalf("want 3 free changes over 180 days, got %d over %d", cfg.StudyChangeFreeLimit, cfg.StudyChangeWindowDays)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.updated", "user_id": admin.ID})
}

func TestAdminsFilterStudyChangeRequestsAndKeepTheirFiltersAfterADecision(t *testing.T) {
	client := tests.New(t)
	freeStudyChanges(t, client, 0)
	admin := client.Create(factories.Staff(models.Admin))
	science := client.Create(factories.Student)
	business := client.Create(factories.Student)

	client.ActingAs(&science).From("/profile").Put("/profile", url.Values{
		"name": {"Science Student"}, "track": {"hsc-science"}, "reason": {"I need the HSC curriculum."},
	}).AssertRedirect("/profile")
	client.ActingAs(&business).From("/profile").Put("/profile", url.Values{
		"name": {"Business Student"}, "track": {"hsc-business"}, "reason": {"I moved to the business group."},
	}).AssertRedirect("/profile")
	change := latestChange(t, client, science.ID)
	as := client.ActingAs(&admin)

	as.Get("/admin/student-profile-changes").
		AssertOK().
		AssertProp("filters.status", "all").
		AssertProp("pending", 2).
		AssertProp("requests.total", 2)
	as.Get("/admin/student-profile-changes?track=hsc-business").
		AssertOK().
		AssertProp("requests.total", 1).
		AssertProp("requests.data.0.to_track", "hsc-business")
	as.Get("/admin/student-profile-changes?search=Science").
		AssertOK().
		AssertProp("requests.total", 1).
		AssertProp("requests.data.0.user.name", "Science Student")

	as.Put(fmt.Sprintf("/admin/student-profile-changes/%d?search=Science", change.ID), url.Values{
		"status": {"approved"},
	}).AssertRedirect("/admin/student-profile-changes?search=Science")

	// Reviewed requests stay in the list, after the pending ones.
	as.Get("/admin/student-profile-changes").
		AssertOK().
		AssertProp("requests.total", 2).
		AssertProp("pending", 1).
		AssertProp("requests.data.0.status", "pending").
		AssertProp("requests.data.1.status", "approved")
	as.Get("/admin/student-profile-changes?status=pending").AssertOK().AssertProp("requests.total", 1)
	as.Get("/admin/student-profile-changes?status=approved").
		AssertOK().
		AssertProp("requests.total", 1).
		AssertProp("requests.data.0.status", "approved").
		AssertProp("requests.data.0.reviewer.id", admin.ID)
	as.Get("/admin/student-profile-changes?status=nonsense").AssertOK().AssertProp("filters.status", "all")
}
