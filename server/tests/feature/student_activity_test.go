package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/permissions"
	"app/settings"
	"app/tests"
)

// keepVisits turns on what is kept about the pages students open.
func keepVisits(t *testing.T, client *laraveltest.Client, kept settings.Activity) {
	t.Helper()
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Activity = kept
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
}

func visitsOf(t *testing.T, client *laraveltest.Client, user int64) []models.PageVisit {
	t.Helper()
	visits, err := model.Query[models.PageVisit]().WhereEq("user_id", user).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return visits
}

// practised gives a student a practice test with answers at these times, the first ones right.
func practised(t *testing.T, client *laraveltest.Client, user *models.User, right int, at ...time.Time) {
	t.Helper()
	physics := subject(t, client, "ssc_phy")
	client.ActingAs(user).Post("/tests", url.Values{"mode": {"practice"}, "subject_ids[0]": {id(physics.ID)}, "count": {"5"}})
	attempt := latestAttempt(t, client, user.ID)
	if _, err := db.Exec(client.Context(), `update attempts set started_at = ? where id = ?`, at[0], attempt.ID); err != nil {
		t.Fatal(err)
	}
	for i, when := range at {
		_, err := db.Exec(client.Context(), `update attempt_answers set answered_at = ?, is_correct = ? where id = (select id from attempt_answers where attempt_id = ? order by position offset ? limit 1)`,
			when, i < right, attempt.ID, i)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestNothingAboutVisitsIsKeptUntilAnAdminTurnsItOn(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/dashboard").AssertOK()
	if got := visitsOf(t, client, student.ID); len(got) != 0 {
		t.Fatalf("kept %d visits with the setting off", len(got))
	}
}

func TestVisitsKeepThePageAndTheDistrictOnly(t *testing.T) {
	client := tests.New(t)
	keepVisits(t, client, settings.Activity{Pages: true, Area: true, KeepDays: 30})
	student := client.Create(factories.Student)
	as := client.ActingAs(&student).WithIP("14.1.100.7")

	as.Get("/subjects/ssc_phy").AssertOK()
	as.Get("/subjects/ssc_phy").AssertOK()
	as.Get("/friends").AssertOK()
	as.Get("/subjects/no-such-subject").AssertNotFound()
	chapter := chapterOf(t, client, "ssc_phy", 1)
	as.Get(fmt.Sprintf("/read/%d", chapter.ID)).AssertOK()

	visits := visitsOf(t, client, student.ID)
	if len(visits) != 2 {
		t.Fatalf("kept %d visits, want the subject once and the chapter: %+v", len(visits), visits)
	}
	if v := visits[0]; *v.Page != "subjects.show" || v.SubjectID == nil || *v.SubjectID != chapter.SubjectID || v.Area == nil || *v.Area != "Dhaka" {
		t.Errorf("wrong visit: %+v", v)
	}
	if v := visits[1]; *v.Page != "reading.show" || v.ChapterID == nil || *v.ChapterID != chapter.ID || *v.SubjectID != chapter.SubjectID {
		t.Errorf("wrong visit: %+v", v)
	}

	// Staff who look at the student pages are not students.
	admin := client.Create(factories.SuperAdmin.HasOne("student", factories.StudentProfile))
	client.ActingAs(&admin).Get("/dashboard").AssertOK()
	if got := visitsOf(t, client, admin.ID); len(got) != 0 {
		t.Errorf("kept %d visits of staff", len(got))
	}
}

func TestOnlyWhatIsTurnedOnIsKept(t *testing.T) {
	client := tests.New(t)
	keepVisits(t, client, settings.Activity{Area: true, KeepDays: 30})
	student := client.Create(factories.Student)
	as := client.ActingAs(&student).WithIP("14.1.100.7")
	as.Get("/dashboard").AssertOK()
	as.Get("/books").AssertOK()
	visits := visitsOf(t, client, student.ID)
	if len(visits) != 1 || visits[0].Page != nil || *visits[0].Area != "Dhaka" {
		t.Fatalf("want one area without a page, got %+v", visits)
	}

	keepVisits(t, client, settings.Activity{Pages: true, KeepDays: 30})
	as.Get("/books").AssertOK()
	visits = visitsOf(t, client, student.ID)
	if len(visits) != 2 || *visits[1].Page != "books.index" || visits[1].Area != nil {
		t.Fatalf("want a page without an area, got %+v", visits)
	}
}

func TestOldVisitsAreDeleted(t *testing.T) {
	client := tests.New(t)
	keepVisits(t, client, settings.Activity{Pages: true, KeepDays: 7})
	student := client.Create(factories.Student)
	now := date.Now(client.Context())
	for _, days := range []int{6, 8} {
		visit := models.PageVisit{UserID: student.ID, Page: new("dashboard"), VisitedAt: now.AddDate(0, 0, -days)}
		if err := model.Create(client.Context(), &visit); err != nil {
			t.Fatal(err)
		}
	}
	if err := actions.SweepVisits(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := visitsOf(t, client, student.ID); len(got) != 1 {
		t.Errorf("%d visits left, want 1", len(got))
	}
}

func TestStaffSeeAStudentsDaysAndLog(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)
	today := actions.Today(client.Context())
	// Half past midnight in Bangladesh is still the day before in UTC.
	night := time.Date(today.Year(), today.Month(), today.Day()-3, 0, 30, 0, 0, actions.Dhaka)
	practised(t, client, &student, 1, night, night.Add(4*time.Minute), night.Add(40*time.Minute))
	evening := night.AddDate(0, 0, 1).Add(19 * time.Hour)
	practised(t, client, &student, 2, evening, evening.Add(2*time.Minute))
	first, second := night.Format(time.DateOnly), evening.Format(time.DateOnly)

	page := client.ActingAs(&admin).Get(fmt.Sprintf("/admin/student-activity/%d?from=%s&to=%s", student.ID, first, second)).
		AssertOK().AssertInertia("Admin/StudentActivity/Show").
		AssertProp("dates.from", first).AssertProp("dates.to", second).
		AssertProp("activity.days.0.answers", 3).AssertProp("activity.days.0.right", 1).AssertProp("activity.days.0.wrong", 2).
		AssertProp("activity.days.0.minutes", 6).
		AssertProp("activity.days.1.answers", 2).AssertPropMissing("activity.days.2").
		AssertProp("activity.hours.0", 2).AssertProp("activity.hours.1", 1).AssertProp("activity.hours.19", 2).
		AssertProp("activity.subjects.0.answers", 5).AssertProp("activity.subjects.0.right", 3).
		AssertProp("day", second)
	page.AssertProp("log.0.kind", "started").AssertProp("log.1.kind", "answered").AssertProp("log.1.count", 2).AssertProp("log.1.right", 2)

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/student-activity/%d?from=%s&to=%s&day=%s", student.ID, first, second, first)).
		AssertProp("day", first).AssertProp("log.1.count", 3)
	client.AssertDatabaseCount("audit_logs", 1)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "student.activity_viewed", "subject_id": student.ID, "user_id": admin.ID})

	file := client.ActingAs(&admin).Get(fmt.Sprintf("/admin/student-activity/%d/export?from=%s&to=%s", student.ID, first, second)).AssertOK()
	if lines := strings.Count(string(file.Body), "\n"); lines != 5 {
		t.Errorf("%d lines in the file, want a heading and four things:\n%s", lines, file.Body)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "student.activity_exported", "subject_id": student.ID})
}

func TestEveryKindOfLogLineCanBeRead(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)
	now := date.Now(client.Context()).UTC()
	for _, sql := range []string{
		`insert into page_visits (user_id, page, chapter_id, visited_at) values (?, 'reading.show', ?, ?)`,
		`insert into xp_events (user_id, kind, ref, points, day, created_at) select u, 'level', 'level:' || c || ':3', 0, at::date, at from (select ?::bigint u, ?::bigint c, ?::timestamp at) x`,
	} {
		if _, err := db.Exec(client.Context(), sql, student.ID, chapter.ID, now); err != nil {
			t.Fatal(err)
		}
	}
	question, err := model.Query[models.Question]().WhereEq("chapter_id", chapter.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Post("/bookmarks", url.Values{"question_id": {id(question.ID)}})

	today := actions.Today(client.Context())
	log, err := actions.ActivityLog(client.Context(), student.ID, today, today)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]actions.LogLine{}
	for _, line := range log {
		seen[line.Kind] = line
	}
	if l := seen["page"]; l.LabelEn != "Chapter reading" || l.Chapter == nil || *l.Chapter != chapter.Name {
		t.Errorf("wrong page line: %+v", l)
	}
	if l := seen["level"]; l.LabelEn != "Strong" || l.Chapter == nil {
		t.Errorf("wrong level line: %+v", l)
	}
	if l := seen["bookmark"]; l.NameEn == nil {
		t.Errorf("no subject on the bookmark: %+v", l)
	}
	if _, ok := seen["joined"]; !ok {
		t.Error("joining is not in the log")
	}
}

func TestTheListShowsWhoWasActive(t *testing.T) {
	client := tests.New(t)
	active, quiet := client.Create(factories.Student), client.Create(factories.Student)
	practised(t, client, &active, 1, time.Now().Add(-time.Hour), time.Now().Add(-59*time.Minute))
	admin := client.Create(factories.SuperAdmin)
	as := client.ActingAs(&admin)

	as.Get("/admin/student-activity").AssertOK().AssertInertia("Admin/StudentActivity/Index").
		AssertProp("students.total", 1).AssertProp("students.data.0.id", active.ID).
		AssertProp("students.data.0.totals.answers", 2).AssertProp("students.data.0.totals.right", 1)
	as.Get("/admin/student-activity?search="+url.QueryEscape(*quiet.Email)).
		AssertProp("students.total", 1).AssertProp("students.data.0.id", quiet.ID).AssertProp("students.data.0.totals.answers", 0)
}

func TestActivityFollowsTheScopeOfStaff(t *testing.T) {
	client := tests.New(t)
	inside, outside := client.Create(pupilIn("Sylhet")), client.Create(pupilIn("Dhaka"))
	staff := staffWith(t, client, models.Scope{Districts: []string{"Sylhet"}}, permissions.StudentsActivity)
	as := client.ActingAs(staff)

	as.Get("/admin/student-activity?search=%40").AssertOK().AssertProp("students.total", 1).AssertProp("students.data.0.id", inside.ID).
		AssertProp("canKeep", false)
	as.Get(fmt.Sprintf("/admin/student-activity/%d", inside.ID)).AssertOK()
	as.Get(fmt.Sprintf("/admin/student-activity/%d", outside.ID)).AssertNotFound()
	as.Get(fmt.Sprintf("/admin/student-activity/%d/export", outside.ID)).AssertNotFound()
	as.Put("/admin/student-activity", url.Values{"pages": {"1"}, "keep_days": {"30"}}).AssertForbidden()

	// Seeing the list of students is not enough to follow one of them.
	viewer := client.ActingAs(staffWith(t, client, models.Scope{}, permissions.StudentsView))
	viewer.Get("/admin/student-activity").AssertForbidden()
	viewer.Get(fmt.Sprintf("/admin/student-activity/%d", inside.ID)).AssertForbidden()
}

func TestAdminsSetWhatIsKept(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	as := client.ActingAs(&admin).From("/admin/student-activity")
	as.Put("/admin/student-activity", url.Values{"pages": {"1"}, "area": {"1"}, "keep_days": {"365"}}).AssertRedirectBackWithErrors("keep_days")
	as.Put("/admin/student-activity", url.Values{"pages": {"1"}, "area": {"1"}, "keep_days": {"60"}}).AssertRedirectBackWithoutErrors()
	as.Get("/admin/student-activity").AssertProp("kept.pages", true).AssertProp("kept.area", true).AssertProp("kept.keep_days", 60)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.activity_updated"})
}
