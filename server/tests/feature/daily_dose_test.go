package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func xpTotal(t *testing.T, client *laraveltest.Client, userID int64, kind string) int {
	t.Helper()
	rows, err := db.Select[int](client.Context(), `select cast(coalesce(sum(points), 0) as integer) from xp_events where user_id = ? and kind = ?`, userID, kind)
	if err != nil {
		t.Fatal(err)
	}

	return rows[0]
}

func streakOf(t *testing.T, client *laraveltest.Client, userID int64) actions.StreakState {
	t.Helper()
	s, err := actions.StreakOf(client.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestTheDailyDosePutsMistakesFirstThenTheNextChapter(t *testing.T) {
	client := tests.New(t)
	fillSubject(t, client, "ssc_phy", 30)
	student := client.Create(factories.Student)

	// One practice answer given wrong becomes due for review.
	phy := subject(t, client, "ssc_phy")
	client.ActingAs(&student).Post("/tests", url.Values{"mode": {"practice"}, "subject_ids[0]": {id(phy.ID)}, "count": {"5"}})
	practice := latestAttempt(t, client, student.ID)
	answerAll(t, client, &student, practice, false)
	missed, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", practice.ID).Pluck[int64](client.Context(), "question_id")
	if err != nil || len(missed) != 5 {
		t.Fatalf("want 5 missed questions, got %v (%v)", missed, err)
	}

	// Mistakes come back the next day.
	client.Travel(24 * time.Hour)
	dose, err := actions.Dose(client.Context(), &student, actions.Today(client.Context()))
	if err != nil {
		t.Fatal(err)
	}
	ids := dose.QuestionIDs.V
	if len(ids) != 10 {
		t.Fatalf("want 10 questions, got %d", len(ids))
	}
	// Review may fill half the set; the rest is new questions.
	for i, q := range ids {
		if (i < 5) != slices.Contains(missed, q) {
			t.Fatalf("want the 5 missed questions first, got %v (missed %v)", ids, missed)
		}
	}
	seen := map[int64]bool{}
	for _, q := range ids {
		if seen[q] {
			t.Fatalf("question %d is in the set twice: %v", q, ids)
		}
		seen[q] = true
	}

	// The set is made once a day: asking again returns the same questions.
	again, err := actions.Dose(client.Context(), &student, actions.Today(client.Context()))
	if err != nil || again.ID != dose.ID {
		t.Fatalf("want the same set, got %v (%v)", again, err)
	}
}

func TestFinishingTheDailyDosePaysXPAndGrowsTheStreak(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC))
	fillSubject(t, client, "ssc_phy", 20)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/today").AssertRedirect("/dashboard")
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("streak.current", 0).AssertProp("week.6.done", false)
	client.ActingAs(&student).Post("/today", url.Values{})
	attempt := latestAttempt(t, client, student.ID)
	if attempt.Mode != models.Daily || attempt.Total != 10 {
		t.Fatalf("want a 10-question Daily Dose, got %s with %d", attempt.Mode, attempt.Total)
	}
	answerAll(t, client, &student, attempt, true)

	client.AssertDatabaseHas("daily_sessions", db.Values{"user_id": student.ID, "attempt_id": attempt.ID})
	if got := xpTotal(t, client, student.ID, models.XPCorrect); got != 20 {
		t.Fatalf("want 2 XP for each of 10 right answers, got %d", got)
	}
	if got := xpTotal(t, client, student.ID, models.XPDaily); got != 20 {
		t.Fatalf("want 20 XP for the finished Daily Dose, got %d", got)
	}
	s := streakOf(t, client, student.ID)
	if s.Current != 1 || !s.DoneToday {
		t.Fatalf("want a 1-day streak done today, got %+v", s)
	}

	// Starting again the same day opens the finished set; no more points.
	client.ActingAs(&student).Post("/today", url.Values{}).AssertRedirect(fmt.Sprintf("/tests/%d", attempt.ID))
	if got := xpTotal(t, client, student.ID, models.XPDaily); got != 20 {
		t.Fatalf("want the day's points once, got %d", got)
	}
	client.ActingAs(&student).Get("/dashboard").AssertOK().
		AssertProp("streak.current", 1).AssertProp("dose.finished", true).AssertProp("dose.answered", 10.0).AssertProp("week.6.done", true)
}

func TestStreakFreezesAndBangladeshDays(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	day1 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	active := func(d time.Time) {
		t.Helper()
		if err := actions.RecordActiveDay(ctx, student.ID, d); err != nil {
			t.Fatal(err)
		}
	}

	for i := range 7 {
		active(day1.AddDate(0, 0, i))
	}
	client.TravelTo(day1.AddDate(0, 0, 7).Add(6 * time.Hour))
	if s := streakOf(t, client, student.ID); s.Current != 7 || s.Freezes != 1 {
		t.Fatalf("want 7 days and a freeze earned, got %+v", s)
	}

	// Missing one day uses the freeze.
	client.TravelTo(day1.AddDate(0, 0, 8).Add(6 * time.Hour))
	if s := streakOf(t, client, student.ID); s.Current != 7 {
		t.Fatalf("want the freeze to hold the streak while a day is missed, got %+v", s)
	}
	active(day1.AddDate(0, 0, 8))
	if s := streakOf(t, client, student.ID); s.Current != 8 || s.Freezes != 0 || s.Best != 8 {
		t.Fatalf("want 8 days with the freeze used, got %+v", s)
	}

	// Missing two days with no freeze left breaks it.
	client.TravelTo(day1.AddDate(0, 0, 11).Add(6 * time.Hour))
	if s := streakOf(t, client, student.ID); s.Current != 0 || s.Best != 8 {
		t.Fatalf("want a broken streak shown as 0, got %+v", s)
	}
	active(day1.AddDate(0, 0, 11))
	if s := streakOf(t, client, student.ID); s.Current != 1 || s.Best != 8 {
		t.Fatalf("want a new run of 1 with the best kept, got %+v", s)
	}

	// 7 pm UTC is 1 am the next day in Dhaka.
	client.TravelTo(time.Date(2026, 12, 18, 19, 0, 0, 0, time.UTC))
	if got := actions.Today(ctx).Format(time.DateOnly); got != "2026-12-19" {
		t.Fatalf("want the Bangladesh date 2026-12-19, got %s", got)
	}
	client.TravelTo(time.Date(2026, 12, 18, 17, 59, 0, 0, time.UTC))
	if got := actions.Today(ctx).Format(time.DateOnly); got != "2026-12-18" {
		t.Fatalf("want the Bangladesh date 2026-12-18 before 6 pm UTC, got %s", got)
	}
}

func TestTheAppGetsTomorrowsSetAndSyncsItsDays(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC))
	fillSubject(t, client, "ssc_phy", 30)
	student := client.Create(factories.Student)
	app := tokenBrowser(t, client, &student)

	app.GetJSON("/api/v1/daily").AssertOK().
		AssertJSONPath("day", "2026-12-20").
		AssertJSONPath("sets.0.day", "2026-12-20").
		AssertJSONPath("sets.1.day", "2026-12-21").
		AssertJSONPath("sets.0.finished", false).
		AssertJSONPath("streak.current", 0)

	dose, err := model.Query[models.DailySession]().WhereEq("user_id", student.ID).WhereEq("day", time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	answers := []map[string]any{}
	for _, q := range dose.QuestionIDs.V {
		opts, err := model.Query[models.QuestionOption]().WhereEq("question_id", q).OrderBy("position").Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		for i, o := range opts {
			if o.IsCorrect {
				answers = append(answers, map[string]any{"question_id": q, "choice": i})
			}
		}
	}

	// Half the answers come straight in, the rest through sync after being offline.
	app.PostJSON("/api/v1/daily/2026-12-20/answers", map[string]any{"answers": answers[:5]}).AssertOK().AssertJSONPath("finished", false)
	app.PostJSON("/api/v1/sync", map[string]any{
		"daily": []map[string]any{{"day": "2026-12-20", "answers": answers[5:]}},
		"days":  []map[string]any{{"day": "2026-12-20", "answered": 40, "correct": 30}},
	}).AssertOK().AssertJSONPath("streak.current", 1)

	client.AssertDatabaseHas("daily_sessions", db.Values{"id": dose.ID})
	if s := streakOf(t, client, student.ID); s.Current != 1 {
		t.Fatalf("want the synced set to count for the day, got %+v", s)
	}
	// The app counted 30 right (60 XP); the server had 10 right (20 XP), so the app's higher count tops it up by 40.
	if got := xpTotal(t, client, student.ID, models.XPApp); got != 40 {
		t.Fatalf("want 40 XP topped up from the app, got %d", got)
	}
	// A lower count later changes nothing.
	app.PostJSON("/api/v1/sync", map[string]any{"days": []map[string]any{{"day": "2026-12-20", "answered": 5, "correct": 5}}}).AssertOK()
	if got := xpTotal(t, client, student.ID, models.XPApp); got != 40 {
		t.Fatalf("want the higher count to win, got %d", got)
	}
	app.PostJSON("/api/v1/daily/2026-12-30/answers", map[string]any{"answers": answers[:1]}).AssertStatus(422)
}

func TestAdminsTuneTheDailyDoseAndRestoreStreaks(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	student := client.Create(factories.Student)
	form := url.Values{
		"daily_count": {"12"}, "review_share": {"40"}, "xp_correct": {"3"}, "xp_review": {"4"},
		"xp_daily": {"25"}, "xp_mock": {"35"}, "freeze_after": {"5"}, "max_freezes": {"2"}, "practised_after": {"10"}, "strong_score": {"70"},
		"mastered_score": {"80"}, "mastery_answers": {"10"}, "mastery_days": {"2"}, "decay_after_days": {"21"}, "decay_per_week": {"5"}, "xp_level": {"15"},
	}

	client.ActingAs(&reviewer).Get("/admin/study-settings").AssertForbidden()
	client.ActingAs(&reviewer).From("/admin/study-settings").Put("/admin/study-settings", form).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/study-settings").AssertOK().AssertInertia("Admin/StudySettings").AssertProp("study.daily_count", 10)
	client.ActingAs(&admin).From("/admin/study-settings").Put("/admin/study-settings", url.Values{"daily_count": {"1"}}).AssertRedirectBackWithErrors("daily_count")
	client.ActingAs(&admin).From("/admin/study-settings").Put("/admin/study-settings", form).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get("/admin/study-settings").AssertProp("study.daily_count", 12).AssertProp("study.max_freezes", 2)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.study_updated", "user_id": admin.ID})

	path := fmt.Sprintf("/admin/users/%d/streak", student.ID)
	client.ActingAs(&reviewer).From("/admin/users").Post(path, url.Values{"current": {"9"}}).AssertForbidden()
	client.ActingAs(&admin).From("/admin/users").Post(path, url.Values{"current": {"9"}}).AssertRedirectBackWithoutErrors()
	if s := streakOf(t, client, student.ID); s.Current != 9 || s.Best != 9 {
		t.Fatalf("want the streak back at 9, got %+v", s)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "student.streak_restored", "user_id": admin.ID})
}

func TestTheDashboardShowsAStartedDailyDoseAndCountsOnlyAnsweredTests(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC))
	fillSubject(t, client, "ssc_phy", 20)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("dose.started", false).AssertProp("unfinished", nil).AssertProp("stats.tests", 0.0)

	client.ActingAs(&student).Post("/today", url.Values{})
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("dose.started", true).AssertProp("unfinished", nil).AssertProp("stats.tests", 0.0)

	answerAll(t, client, &student, latestAttempt(t, client, student.ID), true)
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("stats.tests", 1.0)
}

func TestHomeOffersTheUnfinishedTestToContinue(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC))
	fillSubject(t, client, "ssc_phy", 20)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Post("/placement", nil)
	test := latestAttempt(t, client, student.ID)
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("unfinished.id", float64(test.ID))

	// Once its time is up there is nothing to continue.
	client.TravelTo(time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC))
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("unfinished", nil)
}

func TestHomeMarksADaySavedByAStreakFreeze(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	day1 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	finish := func(d time.Time) {
		t.Helper()
		now := d.Add(8 * time.Hour)
		if err := model.Create(ctx, &models.DailySession{UserID: student.ID, Day: d, FinishedAt: &now}); err != nil {
			t.Fatal(err)
		}
		if err := actions.RecordActiveDay(ctx, student.ID, d); err != nil {
			t.Fatal(err)
		}
	}

	// Seven days earn a freeze; day 8 is missed and saved by it; day 9 is done.
	for i := range 7 {
		finish(day1.AddDate(0, 0, i))
	}
	finish(day1.AddDate(0, 0, 8))
	client.TravelTo(day1.AddDate(0, 0, 9).Add(6 * time.Hour))

	// The week ends today, day 10: day 8 (index 4) was frozen, day 9 (index 5) done, today (index 6) not yet.
	client.ActingAs(&student).Get("/dashboard").AssertOK().
		AssertProp("week.3.done", true).
		AssertProp("week.4.done", false).
		AssertProp("week.4.frozen", true).
		AssertProp("week.5.done", true).
		AssertProp("week.5.frozen", false).
		AssertProp("week.6.done", false).
		AssertProp("week.6.frozen", false)
}
