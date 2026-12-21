package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStudyProfileChangesNeedReasonAndAdminApproval(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	as := client.ActingAs(&student)

	as.From("/profile").Put("/profile", url.Values{
		"name": {"Student"}, "track": {"hsc-science"},
	}).AssertRedirectBackWithErrors("reason")

	as.From("/profile").Put("/profile", url.Values{
		"name": {"Student"}, "track": {"hsc-science"}, "reason": {"I changed schools and need the HSC subjects."},
	}).AssertRedirect("/profile")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science"})

	change, err := model.Query[models.StudentProfileChange]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if change.Status != models.StudentProfileChangePending {
		t.Fatalf("want pending request, got %q", change.Status)
	}

	as.Get("/profile").
		AssertOK().
		AssertProp("studyChange.status", "pending").
		AssertProp("auth.user.track", "ssc-science")
	client.ActingAs(&admin).Get("/admin/student-profile-changes").
		AssertOK().
		AssertInertia("Admin/StudentProfileChanges").
		AssertProp("requests.total", 1).
		AssertProp("requests.data.0.user.name", "Student")

	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/student-profile-changes/%d", change.ID), url.Values{
		"status": {"approved"},
	}).AssertRedirect("/admin/student-profile-changes")

	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "level": "hsc", "track": "hsc-science"})
	client.AssertDatabaseHas("student_profile_changes", db.Values{"id": change.ID, "status": "approved"})
}

func TestStudentsFillInABlankClassWithoutApproval(t *testing.T) {
	client := tests.New(t)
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
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	as := client.ActingAs(&student).From("/profile")

	as.Put("/profile", url.Values{
		"name": {"Student"}, "track": {"hsc-science"}, "reason": {"I need the HSC curriculum."},
	}).AssertRedirect("/profile")
	as.Put("/profile", url.Values{
		"name": {"Student"}, "track": {"bcs-preli"}, "reason": {"I changed my exam plan."},
	}).AssertRedirectBackWithErrors("track")

	change, err := model.Query[models.StudentProfileChange]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	adminRequest := fmt.Sprintf("/admin/student-profile-changes/%d", change.ID)
	client.ActingAs(&admin).From(adminRequest).Put(adminRequest, url.Values{
		"status": {"rejected"},
	}).AssertRedirectBackWithErrors("review_note")

	client.ActingAs(&admin).Put(adminRequest, url.Values{
		"status": {"rejected"}, "review_note": {"Please submit your school document first."},
	}).AssertRedirect("/admin/student-profile-changes")

	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science"})
	client.AssertDatabaseHas("student_profile_changes", db.Values{"id": change.ID, "status": "rejected"})
	client.ActingAs(&student).Get("/profile").
		AssertOK().
		AssertProp("studyChange.status", "rejected").
		AssertProp("studyChange.review_note", "Please submit your school document first.")
}
