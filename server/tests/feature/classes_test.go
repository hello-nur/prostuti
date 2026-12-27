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
	client.ActingAs(&teacher).Get("/teacher").AssertForbidden()
	client.ActingAs(&teacher).Get("/dashboard").AssertRedirect("/teach")

	application, err := model.Query[models.TeacherApplication]().WhereEq("user_id", teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&teacher).From("/admin/teachers").Put(fmt.Sprintf("/admin/teachers/%d", application.ID), url.Values{"approve": {"true"}}).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/teachers").AssertOK().AssertInertia("Admin/Teachers").AssertProp("applications.data.0.status", models.Pending).
		AssertProp("alerts.0.label", "Teachers waiting for approval")
	client.ActingAs(&admin).From("/admin/teachers").Put(fmt.Sprintf("/admin/teachers/%d", application.ID), url.Values{"approve": {"true"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "teacher.approved", "user_id": admin.ID})

	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": teacher.ID, "url": "/teacher"})
	client.ActingAs(&teacher).Get("/admin").AssertRedirect("/teacher")
	client.ActingAs(&teacher).Get("/teacher").AssertOK().AssertInertia("Teacher/Home").AssertProp("auth.user.only_teaches", true)

	// The teacher opens a class and sets a chemistry set due tomorrow.
	as := client.ActingAs(&teacher).From("/teacher/classes")
	as.Post("/teacher/classes", url.Values{"name": {"Class 9 Science A"}})
	class, err := model.Query[models.Classroom]().WhereEq("teacher_id", teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	chemistry := subject(t, client, "ssc_che")
	due := client.Now().In(actions.Dhaka).AddDate(0, 0, 1).Format("2006-01-02T15:04")
	path := fmt.Sprintf("/teacher/classes/%d/homework", class.ID)
	as.Post(path, url.Values{"kind": {models.AssignPractice}, "title": {"Acids"}, "count": {"5"}}).AssertRedirectBackWithErrors("subject_id", "due_at")
	as.Post(path, url.Values{"kind": {models.AssignPractice}, "title": {"Acids"}, "subject_id": {id(chemistry.ID)}, "count": {"5"}, "due_at": {due}}).
		AssertRedirect(fmt.Sprintf("/teacher/classes/%d", class.ID))
	client.ActingAs(&teacher).Get(path+"/create").AssertOK().AssertProp("subject_id", chemistry.ID)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "assignment.created", "user_id": teacher.ID})
	assignment, err := model.Query[models.Assignment]().WhereEq("classroom_id", class.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Another teacher can neither see nor change this class.
	other := client.Create(factories.WithRole(models.TeacherRole, models.Scope{Schools: []string{id(school.ID)}}))
	client.ActingAs(&other).Get(fmt.Sprintf("/teacher/classes/%d", class.ID)).AssertNotFound()
	client.ActingAs(&other).From("/teacher/classes").Post(path, url.Values{"kind": {models.AssignPractice}, "title": {"x"}, "subject_id": {id(chemistry.ID)}, "count": {"5"}, "due_at": {due}}).
		AssertNotFound()
	client.ActingAs(&other).Get("/teacher/classes").AssertOK().AssertPropMissing("classes.data.0")
	client.ActingAs(&other).Get("/admin/classes").AssertForbidden()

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
	client.ActingAs(&teacher).Get(fmt.Sprintf("/teacher/classes/%d", class.ID)).AssertOK().AssertInertia("Teacher/Classes/Show").
		AssertProp("students.0.user_id", student.ID).AssertProp("students.0.done", 1).
		AssertProp("homework.data.0.finished", 1).AssertProp("homework.data.0.average", 100)
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/classes/%d", class.ID)).AssertOK().AssertInertia("Admin/Classes/Show").AssertProp("students.0.done", 1)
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

func TestTeachersSeeEachStudentsMarksAndWhatTheClassGotWrong(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	class := models.Classroom{TeacherID: teacher.ID, Name: "Class 10", InviteCode: "MARKS1"}
	if err := model.Create(ctx, &class); err != nil {
		t.Fatal(err)
	}
	right, wrong, away, idle := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	for _, s := range []models.User{right, wrong, away, idle} {
		client.ActingAs(&s).From("/classes").Post("/class-members", url.Values{"code": {"MARKS1"}}).AssertRedirectBackWithoutErrors()
	}
	chapter := chapterOf(t, client, "ssc_phy", 1)
	path := fmt.Sprintf("/teacher/classes/%d/homework", class.ID)
	at := func(d time.Duration) string { return client.Now().In(actions.Dhaka).Add(d).Format("2006-01-02T15:04") }
	form := url.Values{"kind": {models.AssignMock}, "subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)}, "count": {"3"}, "minutes": {"3"}}

	// A time that passed is refused; without a title the chapter names the homework.
	form.Set("due_at", at(-time.Hour))
	client.ActingAs(&teacher).From(path+"/create").Post(path, form).AssertRedirectBackWithErrors("due_at")
	form.Set("due_at", at(time.Hour))
	client.ActingAs(&teacher).From(path+"/create").Post(path, form).AssertRedirect(fmt.Sprintf("/teacher/classes/%d", class.ID))
	homework, err := model.Query[models.Assignment]().WhereEq("classroom_id", class.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if homework.Title == "" {
		t.Fatal("want the chapter's name as the title")
	}

	start := func(s *models.User) models.Attempt {
		client.ActingAs(s).Post(fmt.Sprintf("/assignments/%d/attempt", homework.ID), nil)
		return latestAttempt(t, client, s.ID)
	}
	first := start(&right)
	answerAll(t, client, &right, first, true)
	second := start(&wrong)
	answerAll(t, client, &wrong, second, false)

	// Nothing of a running test shows.
	page := fmt.Sprintf("%s/%d", path, homework.ID)
	client.ActingAs(&teacher).Get(page).AssertOK().AssertProp("homework.finished", 0).AssertPropMissing("missed.0")

	client.ActingAs(&right).Post(fmt.Sprintf("/tests/%d/submission", first.ID), nil)
	client.ActingAs(&wrong).Post(fmt.Sprintf("/tests/%d/submission", second.ID), nil)
	// This one leaves with every answer right; the test is handed in when its time ends, which was before the due time.
	third := start(&away)
	answerAll(t, client, &away, third, true)
	client.Travel(3 * time.Hour)

	result := client.ActingAs(&teacher).Get(page).AssertOK().AssertInertia("Teacher/Homework/Show").
		AssertProp("homework.finished", 3).AssertProp("homework.students", 4).AssertProp("homework.average", 67).
		AssertProp("missed.0.wrong", 1)
	marks := result.Prop[[]actions.HomeworkMark]("marks")
	got := map[int64]actions.HomeworkMark{}
	for _, m := range marks {
		got[m.UserID] = m
	}
	if m := got[right.ID]; m.Correct != 3 || m.Total != 3 || m.Late {
		t.Fatalf("right: %+v", m)
	}
	if m := got[wrong.ID]; m.Correct != 0 || m.Total != 3 || m.CompletedAt == nil {
		t.Fatalf("wrong: %+v", m)
	}
	if m := got[away.ID]; m.CompletedAt == nil || m.Late || m.Correct != 3 {
		t.Fatalf("away: %+v", m)
	}
	if m := got[idle.ID]; m.Started || m.CompletedAt != nil || !m.Late {
		t.Fatalf("idle: %+v", m)
	}

	// Opening it again shows the finished test, so the marks stay as they were.
	if again := start(&right); again.ID != first.ID {
		t.Fatalf("want the same attempt %d, got %d", first.ID, again.ID)
	}

	stranger := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	client.ActingAs(&stranger).Get(page).AssertNotFound()
	client.ActingAs(&stranger).Delete(page).AssertNotFound()
	client.ActingAs(&teacher).Delete(page).AssertRedirect(fmt.Sprintf("/teacher/classes/%d", class.ID))
	client.AssertDatabaseMissing("assignments", db.Values{"id": homework.ID})
}

func TestChapterHomeworkCountsWhatStudentsAnsweredSinceItWasSet(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	class := models.Classroom{TeacherID: teacher.ID, Name: "Class 10", InviteCode: "CHAP01"}
	if err := model.Create(ctx, &class); err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	client.ActingAs(&student).From("/classes").Post("/class-members", url.Values{"code": {"CHAP01"}})
	chapter := chapterOf(t, client, "ssc_phy", 1)
	a := models.Assignment{ClassroomID: class.ID, Kind: models.AssignChapter, Title: "Units", SubjectID: &chapter.SubjectID, ChapterID: &chapter.ID, Count: 3,
		DueAt: client.Now().Add(48 * time.Hour)}
	if err := model.Create(ctx, &a); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	client.ActingAs(&student).Post(fmt.Sprintf("/assignments/%d/attempt", a.ID), nil)
	attempt := latestAttempt(t, client, student.ID)
	answerAll(t, client, &student, attempt, false)

	page := fmt.Sprintf("/teacher/classes/%d/homework/%d", class.ID, a.ID)
	client.ActingAs(&teacher).Get(page).AssertOK().AssertProp("homework.finished", 0).AssertProp("homework.average", nil).
		AssertProp("marks.0.started", true).AssertProp("marks.0.answered", attempt.Total).AssertProp("marks.0.correct", 0).AssertProp("missed.0.wrong", 1)

	if _, err := db.Exec(ctx, "update mastery set level = ? where user_id = ? and chapter_id = ? and topic_id is null", models.Practised, student.ID, chapter.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&teacher).Get(page).AssertOK().AssertProp("homework.finished", 1)
	client.ActingAs(&student).Get("/classes").AssertOK().AssertProp("assignments.0.late", false)
}

func TestTeachersSignUpFromThePublicPageAndAnswerQuestions(t *testing.T) {
	client := tests.New(t)
	client.Get("/for-teachers").AssertOK().AssertInertia("Teacher/Guide")
	client.Get("/register?as=teacher").AssertOK().AssertProp("teacher", true)
	client.From("/register").Post("/register", url.Values{"as": {"teacher"}, "name": {"Salma Khatun"}, "phone": {"01712345699"}, "password": {"long-enough-1"}}).
		AssertRedirect("/teach")
	// Until they apply and are approved, Home leads back to their request instead of asking for a class.
	client.Get("/dashboard").AssertRedirect("/teach")

	ctx := client.Context()
	student := client.Create(factories.Student)
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	physics := subject(t, client, "ssc_phy")
	q := models.BoardQuestion{UserID: student.ID, SubjectID: physics.ID, Body: "Why does ice float on water?", Status: models.BoardApproved}
	if err := model.Create(ctx, &q); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&teacher).Get("/teacher").AssertProp("waiting", 1)
	client.ActingAs(&teacher).Get("/teacher/questions").AssertOK().AssertProp("items.data.0.id", q.ID)
	client.ActingAs(&teacher).From("/teacher/questions").Post(fmt.Sprintf("/teacher/questions/%d/answers", q.ID), url.Values{"body": {"Ice is less dense than water."}}).
		AssertRedirectBackWithoutErrors()
	client.ActingAs(&teacher).Get("/teacher/questions").AssertPropMissing("items.data.0")
	client.ActingAs(&teacher).Get("/teacher/questions?tab=answered").AssertProp("items.data.0.answers.0.teacher_id", teacher.ID)
}
