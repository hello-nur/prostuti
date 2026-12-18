package feature_test

import (
	"fmt"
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

func TestTeachersAreApprovedRunClassesAndSeeWhoFinishedAssignments(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	school := models.School{NameEn: "Motijheel Model School", NameBn: "মতিঝিল মডেল স্কুল", District: "Dhaka"}
	if err := model.Create(ctx, &school); err != nil {
		t.Fatal(err)
	}

	// A user applies; until approved they have no teacher tools.
	teacher := client.Create(factories.User)
	client.ActingAs(&teacher).From("/teach").Post("/teach", url.Values{"note": {"Chemistry, Class 9–10"}}).AssertRedirectBackWithErrors("school_id")
	client.ActingAs(&teacher).From("/teach").Post("/teach", url.Values{"school_id": {id(school.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&teacher).Get("/admin/classes").AssertForbidden()

	application, err := model.Query[models.TeacherApplication]().WhereEq("user_id", teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&teacher).From("/admin/teachers").Put(fmt.Sprintf("/admin/teachers/%d", application.ID), url.Values{"approve": {"true"}}).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/teachers").AssertOK().AssertInertia("Admin/Teachers").AssertProp("applications.0.status", models.Pending)
	client.ActingAs(&admin).From("/admin/teachers").Put(fmt.Sprintf("/admin/teachers/%d", application.ID), url.Values{"approve": {"true"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "teacher.approved", "user_id": admin.ID})

	// The teacher opens a class and sets a chemistry set due tomorrow.
	as := client.ActingAs(&teacher).From("/admin/classes")
	as.Post("/admin/classes", url.Values{"name": {"Class 9 Science A"}}).AssertRedirectBackWithoutErrors()
	class, err := model.Query[models.Classroom]().WhereEq("teacher_id", teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	chemistry := subject(t, client, "ssc_che")
	due := client.Now().In(actions.Dhaka).AddDate(0, 0, 1).Format("2006-01-02T15:04")
	path := fmt.Sprintf("/admin/classes/%d/assignments", class.ID)
	as.Post(path, url.Values{"kind": {models.AssignPractice}, "title": {"Acids"}, "count": {"5"}}).AssertRedirectBackWithErrors("subject_id", "due_at")
	as.Post(path, url.Values{"kind": {models.AssignPractice}, "title": {"Acids"}, "subject_id": {id(chemistry.ID)}, "count": {"5"}, "due_at": {due}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "assignment.created", "user_id": teacher.ID})
	assignment, err := model.Query[models.Assignment]().WhereEq("classroom_id", class.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Another teacher can neither see nor change this class.
	other := client.Create(factories.WithRole(models.TeacherRole, models.Scope{Schools: []string{id(school.ID)}}))
	client.ActingAs(&other).Get(fmt.Sprintf("/admin/classes/%d", class.ID)).AssertNotFound()
	client.ActingAs(&other).From("/admin/classes").Post(path, url.Values{"kind": {models.AssignPractice}, "title": {"x"}, "subject_id": {id(chemistry.ID)}, "count": {"5"}, "due_at": {due}}).
		AssertNotFound()
	client.ActingAs(&other).Get("/admin/classes").AssertOK().AssertPropMissing("classes.0")

	// A student who is not in the class cannot start the assignment; one who joins by code can.
	student := client.Create(factories.Student)
	client.ActingAs(&student).Post(fmt.Sprintf("/assignments/%d/attempt", assignment.ID), nil).AssertNotFound()
	client.ActingAs(&student).From("/classes").Post("/class-members", url.Values{"code": {"NOPE"}}).AssertRedirectBackWithErrors("code")
	client.ActingAs(&student).From("/classes").Post("/class-members", url.Values{"code": {class.InviteCode}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get("/classes").AssertOK().AssertInertia("Classes").
		AssertProp("classes.0.name", "Class 9 Science A").
		AssertProp("assignments.0.title", "Acids").
		AssertProp("assignments.0.completed_at", nil)

	client.ActingAs(&student).Post(fmt.Sprintf("/assignments/%d/attempt", assignment.ID), nil)
	attempt := latestAttempt(t, client, student.ID)
	if attempt.Total != 5 {
		t.Fatalf("want a five-question set, got %d", attempt.Total)
	}
	answerAll(t, client, &student, attempt, true)

	client.ActingAs(&student).Get("/classes").AssertOK().AssertProp("assignments.0.late", false)
	page := client.ActingAs(&student).Get("/classes")
	if page.Prop[any]("assignments.0.completed_at") == nil {
		t.Fatal("want the assignment marked complete")
	}
	client.ActingAs(&teacher).Get(fmt.Sprintf("/admin/classes/%d", class.ID)).AssertOK().AssertInertia("Admin/Classes/Show").
		AssertProp("students.0.user_id", student.ID).
		AssertProp(fmt.Sprintf("students.0.done.%d", assignment.ID), true)
	tokenBrowser(t, client, &student).GetJSON("/api/v1/classes").AssertOK().AssertJSONPath("assignments.0.title", "Acids")
}

func TestLateAssignmentsAreMarkedLate(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	class := models.Classroom{TeacherID: teacher.ID, Name: "Batch B", InviteCode: "LATE01"}
	if err := model.Create(ctx, &class); err != nil {
		t.Fatal(err)
	}
	chemistry := subject(t, client, "ssc_che")
	a := models.Assignment{ClassroomID: class.ID, Kind: models.AssignPractice, Title: "Overdue", SubjectID: &chemistry.ID, Count: 3,
		DueAt: client.Now().Add(-48 * time.Hour)}
	if err := model.Create(ctx, &a); err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	tokenBrowser(t, client, &student).PostJSON("/api/v1/classes/join", map[string]string{"code": "late01"}).AssertOK()
	client.ActingAs(&student).Get("/classes").AssertOK().AssertProp("assignments.0.late", true)
}
