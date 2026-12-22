package feature_test

import (
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/portal"
	"app/settings"
	"app/tests"
)

func TestHomeWalksANewStudentThroughTheFirstSteps(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC))
	fillSubject(t, client, "ssc_phy", 20)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/dashboard").AssertOK().
		AssertProp("guide.0.key", "group").AssertProp("guide.0.done", true).
		AssertProp("guide.1.key", "placement").AssertProp("guide.1.optional", true).
		AssertProp("guide.2.key", "dose").AssertProp("guide.2.done", false).
		AssertProp("guide.3.key", "school").AssertProp("guide.3.done", false)

	client.ActingAs(&student).Post("/today", url.Values{})
	answerAll(t, client, &student, latestAttempt(t, client, student.ID), true)
	client.ActingAs(&student).Get("/dashboard").AssertProp("guide.2.done", true)

	// The optional test does not keep the checklist open once the school is added.
	school := models.School{NameEn: "Big High School", NameBn: "বড় উচ্চ বিদ্যালয়", District: "Dhaka"}
	if err := model.Create(client.Context(), &school); err != nil {
		t.Fatal(err)
	}
	student.Student.SchoolID = &school.ID
	client.ActingAs(&student).Get("/dashboard").AssertProp("guide", nil)

	// Closing it is remembered.
	other := client.Create(factories.Student)
	client.ActingAs(&other).From("/dashboard").Delete("/getting-started").AssertRedirect("/dashboard")
	row, err := model.Query[models.Student]().WhereEq("user_id", other.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.GuideClosedAt == nil {
		t.Fatal("want the closed checklist remembered")
	}
	other.Student = &row
	client.ActingAs(&other).Get("/dashboard").AssertProp("guide", nil)

	// A job seeker has no school to add, and an admin can switch the checklist off.
	job := client.Create(studentIn("jobs", "job-bcs"))
	steps, err := portal.GuideOf(client.Context(), &job, settings.DefaultPortal())
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 {
		t.Fatalf("want three steps for a job seeker, got %+v", steps)
	}
	if steps, err = portal.GuideOf(client.Context(), &job, settings.Portal{}); err != nil || steps != nil {
		t.Fatalf("want no checklist when it is off, got %+v, %v", steps, err)
	}
}

func TestTheMenuHidesPagesWithNothingForTheStudent(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	for _, table := range []string{"quests", "exams", "circulars"} {
		if _, err := db.Table(table).Delete(ctx); err != nil {
			t.Fatal(err)
		}
	}
	hidden := func(track string) []string {
		t.Helper()
		list, err := portal.Hidden(ctx, track)
		if err != nil {
			t.Fatal(err)
		}

		return list
	}

	list := hidden("ssc-science")
	for _, path := range []string{"/quests", "/exams", "/circulars"} {
		if !slices.Contains(list, path) {
			t.Fatalf("want %s hidden while it is empty, got %v", path, list)
		}
	}
	for _, path := range []string{"/books", "/friends", "/results", "/ask", "/tutor", "/ielts/writing"} {
		if slices.Contains(list, path) {
			t.Fatalf("want %s shown, got %v", path, list)
		}
	}

	// A running quest brings its page back, and switching the AI off hides the AI pages. What is empty is remembered
	// for a minute, so this asks for a group not asked for yet.
	quest := models.Quest{TitleEn: "Answer 20", TitleBn: "২০টি উত্তর", Goal: models.GoalAnswers, Target: 20, Period: models.PeriodDay, Active: true}
	if err := model.Create(ctx, &quest); err != nil {
		t.Fatal(err)
	}
	changeSettings(t, client, func(s *settings.Settings) { s.StudentAI = false })
	list = hidden("ssc-business")
	if slices.Contains(list, "/quests") {
		t.Fatalf("want quests shown while one is running, got %v", list)
	}
	for _, path := range []string{"/tutor", "/ai-practice", "/snap", "/ielts/writing", "/ielts/speaking"} {
		if !slices.Contains(list, path) {
			t.Fatalf("want %s hidden while the AI is off, got %v", path, list)
		}
	}

	changeSettings(t, client, func(s *settings.Settings) {
		s.Portal.Pages = map[string]string{"/friends": settings.PageHide, "/exams": settings.PageShow}
	})
	list = hidden("ssc-science")
	if !slices.Contains(list, "/friends") || slices.Contains(list, "/exams") {
		t.Fatalf("want the admin's choices to win, got %v", list)
	}
}

func TestAdminsManageTheStudentPortal(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	reviewer := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	admin := client.Create(factories.SuperAdmin)

	client.ActingAs(&reviewer).Get("/admin/student-portal").AssertForbidden()
	client.ActingAs(&admin).Get("/admin/student-portal").AssertOK().AssertInertia("Admin/StudentPortal").
		AssertProp("portal.getting_started", true).AssertProp("pages.0.path", "/books").AssertProp("portal.league_min", 5)

	form := settings.DefaultPortal()
	form.StepDose = settings.Wording{En: "Do ten questions", Bn: "দশটি প্রশ্ন করো"}
	form.LeagueMin = 8
	form.Pages = map[string]string{"/friends": settings.PageHide, "/ask": settings.PageAuto}
	client.ActingAs(&reviewer).From("/admin").PutJSON("/admin/student-portal", form).AssertForbidden()
	client.ActingAs(&admin).From("/admin/student-portal").PutJSON("/admin/student-portal", form)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.portal_updated", "user_id": admin.ID})
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Portal.LeagueMin != 8 || cfg.Portal.StepDose.En != "Do ten questions" || len(cfg.Portal.Pages) != 1 {
		t.Fatalf("want the form saved with only the changed page, got %+v", cfg.Portal)
	}
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("guide.2.en", "Do ten questions")

	form.StepDose.Bn = ""
	client.ActingAs(&admin).From("/admin/student-portal").PutJSON("/admin/student-portal", form).AssertUnprocessable()
	form = settings.DefaultPortal()
	form.Pages = map[string]string{"/nowhere": settings.PageHide}
	client.ActingAs(&admin).From("/admin/student-portal").PutJSON("/admin/student-portal", form).AssertUnprocessable()
}

func TestASmallLeagueShowsTheNationalBoard(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(midWeek)
	student := client.Create(factories.Student)
	earn(t, client.Context(), student.ID, 10, "a")

	client.ActingAs(&student).Get("/leaderboard").AssertOK().AssertProp("league", nil).AssertProp("filters.view", "national")
}
