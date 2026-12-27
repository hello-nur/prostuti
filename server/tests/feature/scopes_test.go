package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/permissions"
	"app/tests"
)

// staffWith is a staff member with these permissions, limited to a scope.
func staffWith(t *testing.T, client *laraveltest.Client, scope models.Scope, keys ...string) *models.User {
	t.Helper()
	role := models.Role{Slug: fmt.Sprintf("test_%d", time.Now().UnixNano()), NameEn: "Test", NameBn: "Test"}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	for _, key := range append(keys, permissions.DashboardView) {
		if err := model.Create(client.Context(), &models.RolePermission{RoleID: role.ID, Permission: key}); err != nil {
			t.Fatal(err)
		}
	}
	user := client.Create(factories.WithRole(role.Slug, scope))

	return &user
}

func pupilIn(district string) *factory.Factory[models.User] {
	return factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.District = new(district)
	}))
}

func TestStaffOfOneDistrictReachOnlyItsStudents(t *testing.T) {
	client := tests.New(t)
	inside, outside := client.Create(pupilIn("Sylhet")), client.Create(pupilIn("Dhaka"))
	staff := staffWith(t, client, models.Scope{Districts: []string{"Sylhet"}}, permissions.StudentsView, permissions.StudentsEdit, permissions.StudentsBlock)
	as := client.ActingAs(staff)

	as.Get("/admin/students").AssertOK().AssertProp("students.total", 1).AssertProp("students.data.0.id", inside.ID)
	block := url.Values{"role": {"student"}, "blocked": {"1"}}
	as.Put(fmt.Sprintf("/admin/students/%d", outside.ID), block).AssertNotFound()
	as.From("/admin/students").Put(fmt.Sprintf("/admin/students/%d", inside.ID), block).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": outside.ID, "blocked_at": nil})

	for _, u := range []models.User{inside, outside} {
		change := models.StudentProfileChange{UserID: u.ID, FromTrack: "ssc-science", ToTrack: "hsc-science", Status: models.StudentProfileChangePending}
		if err := model.Create(client.Context(), &change); err != nil {
			t.Fatal(err)
		}
		report := models.UserReport{UserID: staff.ID, ReportedID: u.ID, Status: models.UserReportOpen}
		if err := model.Create(client.Context(), &report); err != nil {
			t.Fatal(err)
		}
	}
	as.Get("/admin/student-profile-changes").AssertOK().AssertProp("requests.total", 1).AssertProp("pending", 1).
		AssertProp("requests.data.0.user_id", inside.ID)

	as.Get("/admin/study-groups").AssertOK().AssertProp("userReports.total", 1).AssertProp("userReports.data.0.reported_id", inside.ID)
	as.Put(fmt.Sprintf("/admin/user-reports/%d", outside.ID), url.Values{"action": {"dismiss"}}).AssertNotFound()
	client.AssertDatabaseHas("user_reports", db.Values{"reported_id": outside.ID, "status": models.UserReportOpen})
	as.From("/admin/study-groups").Put(fmt.Sprintf("/admin/user-reports/%d", inside.ID), url.Values{"action": {"dismiss"}}).AssertRedirectBackWithoutErrors()
}

func TestStaffOfOneDistrictReachOnlyItsStudyGroups(t *testing.T) {
	client := tests.New(t)
	inside, outside := client.Create(pupilIn("Sylhet")), client.Create(pupilIn("Dhaka"))
	mine, other := groupOf(t, client, &inside), groupOf(t, client, &outside)
	as := client.ActingAs(staffWith(t, client, models.Scope{Districts: []string{"Sylhet"}}, permissions.StudentsEdit))

	as.Get("/admin/study-groups").AssertOK().AssertProp("groups.total", 1).AssertProp("groups.data.0.id", mine.ID)
	as.Delete(fmt.Sprintf("/admin/study-groups/%d", other.ID)).AssertNotFound()
	as.Post(fmt.Sprintf("/admin/study-groups/%d/ban", other.ID), url.Values{"reason": {"no"}}).AssertNotFound()
	client.AssertDatabaseHas("study_groups", db.Values{"id": other.ID, "banned_at": nil})
	as.From("/admin/study-groups").Post(fmt.Sprintf("/admin/study-groups/%d/ban", mine.ID), url.Values{"reason": {"no"}}).AssertRedirectBackWithoutErrors()

	// The rules are the same for every group in the country.
	as.Put("/admin/community", url.Values{}).AssertForbidden()
	as.Put("/admin/group-rules", url.Values{}).AssertForbidden()
}

func TestExamStaffOfOneTrackReachOnlyItsExams(t *testing.T) {
	client := tests.New(t)
	now := date.Now(client.Context())
	mine := liveExam(t, client, now.Add(time.Hour), now.Add(3*time.Hour), 2)
	hsc := trackOf(t, client, "hsc-science")
	other, everyone := mine, mine
	other.ID, other.TrackID = 0, &hsc.ID
	everyone.ID, everyone.TrackID = 0, nil
	for _, e := range []*models.Exam{&other, &everyone} {
		if err := model.Create(client.Context(), e); err != nil {
			t.Fatal(err)
		}
	}

	as := client.ActingAs(staffWith(t, client, models.Scope{Tracks: []string{"ssc-science"}}, permissions.ExamsManage))
	as.Get("/admin/exams").AssertOK().AssertProp("exams.total", 1).AssertProp("exams.data.0.id", mine.ID)
	as.Get(fmt.Sprintf("/admin/exams/%d", mine.ID)).AssertOK()
	for _, e := range []models.Exam{other, everyone} {
		as.Get(fmt.Sprintf("/admin/exams/%d", e.ID)).AssertForbidden()
		as.Get(fmt.Sprintf("/admin/exams/%d/edit", e.ID)).AssertForbidden()
		as.Delete(fmt.Sprintf("/admin/exams/%d/publication", e.ID)).AssertForbidden()
		as.Delete(fmt.Sprintf("/admin/exams/%d", e.ID)).AssertForbidden()
	}

	exam := url.Values{"title": {"Mock"}, "kind": {"mock"}, "duration_minutes": {"30"}, "negative_mark": {"0"}}
	exam.Set("track_id", id(hsc.ID))
	as.Post("/admin/exams", exam).AssertForbidden()
	exam.Del("track_id")
	as.Post("/admin/exams", exam).AssertForbidden()
	exam.Set("track_id", id(*mine.TrackID))
	as.Post("/admin/exams", exam).AssertOK()
}

func TestSyllabusStaffOfOneSubjectChangeOnlyIt(t *testing.T) {
	client := tests.New(t)
	physics, chemistry := chapterOf(t, client, "ssc_phy", 1), chapterOf(t, client, "ssc_che", 1)
	as := client.ActingAs(staffWith(t, client, models.Scope{Subjects: []string{"ssc_phy"}}, permissions.SyllabusEdit, permissions.AIDrafts))

	as.Get(fmt.Sprintf("/admin/chapters/%d/sheet", physics.ID)).AssertOK()
	as.Get(fmt.Sprintf("/admin/chapters/%d/sheet", chemistry.ID)).AssertForbidden()
	as.Put(fmt.Sprintf("/admin/chapters/%d", chemistry.ID), url.Values{"name": {"x"}}).AssertForbidden()
	as.Post("/admin/topics", url.Values{"chapter_id": {id(chemistry.ID)}, "name": {"x"}}).AssertForbidden()
	as.Post("/admin/levels", url.Values{"slug": {"x"}}).AssertForbidden()
	as.Put(fmt.Sprintf("/admin/tracks/%d", trackOf(t, client, "ssc-science").ID), url.Values{}).AssertForbidden()

	batch := models.AIBatch{ChapterID: chemistry.ID, Count: 1, Difficulty: 1, Language: "en", Status: models.BatchDone}
	if err := model.Create(client.Context(), &batch); err != nil {
		t.Fatal(err)
	}
	as.Get("/admin/ai").AssertOK().AssertProp("batches.total", 0)
	as.Get(fmt.Sprintf("/admin/ai/%d", batch.ID)).AssertForbidden()
	as.Post(fmt.Sprintf("/admin/ai/%d/bookmarks", batch.ID), nil).AssertForbidden()
	as.Post("/admin/ai", url.Values{"chapter_id": {id(chemistry.ID)}, "count": {"1"}, "difficulty": {"1"}, "language": {"en"}}).AssertForbidden()
}

func TestALimitedRoleCarriesNoWholeSitePermission(t *testing.T) {
	client := tests.New(t)
	as := client.ActingAs(staffWith(t, client, models.Scope{Districts: []string{"Sylhet"}}, permissions.WholeSite...))
	for _, page := range []string{"/admin/settings", "/admin/ai-services", "/admin/roles", "/admin/staff", "/admin/audit"} {
		as.Get(page).AssertForbidden()
	}
}

func TestImportsOnlyReachPapersOfTheirSubject(t *testing.T) {
	client := tests.New(t)
	physics, chemistry := chapterOf(t, client, "ssc_phy", 1), chapterOf(t, client, "ssc_che", 1)
	paper := client.Create(factories.QuestionPaper("che-2023", chemistry.SubjectID, "Dhaka", 2023).State(func(_ *factory.Faker, p *models.QuestionPaper) {
		p.RightsStatus = models.PaperRightsAuthorized
	}))
	as := client.ActingAs(staffWith(t, client, models.Scope{Subjects: []string{"ssc_phy"}}, permissions.QuestionsImport))

	as.Get(fmt.Sprintf("/admin/paper-imports/new?paper_id=%d", paper.ID)).AssertNotFound()
	as.Post("/admin/paper-imports", url.Values{"chapter_id": {id(physics.ID)}, "paper_id": {id(paper.ID)}, "source[exam]": {"SSC"},
		"items[0][stem]": {"x"}}).AssertNotFound()
}

func TestStudentsSaveOnlyQuestionsTheyMaySee(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)
	question, err := model.Query[models.Question]().WhereEq("chapter_id", chapter.ID).WhereEq("status", models.Published).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	save := url.Values{"question_id": {id(question.ID)}}
	as := client.ActingAs(&student).From("/bookmarks")

	if err := model.Update(client.Context(), &question, db.Values{"status": models.Draft}); err != nil {
		t.Fatal(err)
	}
	as.Post("/bookmarks", save).AssertRedirectBackWithErrors("question_id")
	client.AssertDatabaseMissing("bookmarks", db.Values{"question_id": question.ID})

	// Staff who write or check questions keep drafts too.
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	client.ActingAs(&reviewer).From("/admin/saved").Post("/bookmarks", save).AssertRedirectBackWithoutErrors()

	if err := model.Update(client.Context(), &question, db.Values{"status": models.Published}); err != nil {
		t.Fatal(err)
	}
	as.Post("/bookmarks", save).AssertRedirectBackWithoutErrors()
}
