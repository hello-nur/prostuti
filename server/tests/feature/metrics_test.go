package feature_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// at is a Bangladesh wall-clock time on 2026-12-day, as the UTC moment the database stores.
func at(day, hour, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, actions.Dhaka).UTC()
}

func dayOn(day int) time.Time {
	return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
}

// seedMetrics fills the source tables around 19 December, the day measured.
func seedMetrics(t *testing.T, ctx context.Context, returned, idle, newcomer, regular, staff models.User) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	joined := func(u models.User, when time.Time) {
		_, err := db.Exec(ctx, `update users set created_at = ? where id = ?`, when, u.ID)
		must(err)
	}
	// Two students joined a week before; one came back on the 19th.
	joined(returned, at(12, 10, 0))
	joined(idle, at(12, 23, 30))
	joined(newcomer, at(19, 9, 0))
	joined(regular, at(1, 9, 0))
	joined(staff, at(1, 9, 0))

	questions, err := db.Select[struct {
		ID int64 `db:"id"`
	}](ctx, `select id from questions order by id limit 4`)
	must(err)
	if len(questions) < 4 {
		t.Fatal("need four questions")
	}
	answer := func(u models.User, when time.Time, q int) {
		attempt, err := db.Table("attempts").InsertGetID(ctx, db.Values{
			"user_id": u.ID, "mode": "practice", "title": "Practice", "settings": "{}", "started_at": when,
			"created_at": when, "updated_at": when,
		})
		must(err)
		must(db.Table("attempt_answers").Insert(ctx, db.Values{
			"attempt_id": attempt, "question_id": questions[q].ID, "position": 1, "is_correct": true, "answered_at": when,
		}))
	}
	answer(returned, at(19, 20, 0), 0)
	answer(newcomer, at(19, 0, 30), 0) // just after midnight in Bangladesh, still the evening before in UTC
	answer(newcomer, at(19, 12, 0), 1)
	answer(newcomer, at(19, 12, 1), 2)
	answer(newcomer, at(20, 0, 30), 3) // the next day
	answer(staff, at(19, 12, 0), 0)
	answer(staff, at(19, 12, 5), 1)

	xp := func(u models.User, kind, ref string, day int) {
		_, err := db.Table("xp_events").InsertOrIgnore(ctx, db.Values{
			"user_id": u.ID, "kind": kind, "ref": ref, "points": 5, "day": dayOn(day), "created_at": at(day, 12, 0),
		})
		must(err)
	}
	// The regular student practised on the app every day of the week, synced as XP.
	for d := 13; d <= 19; d++ {
		xp(regular, models.XPDaily, "day:"+dayOn(d).Format(time.DateOnly), d)
	}
	// One chapter went to Strong and then Mastered on the 19th: one chapter moved.
	xp(regular, models.XPLevel, "level:55:3", 19)
	xp(regular, models.XPLevel, "level:55:4", 19)
	xp(regular, models.XPLevel, "level:56:2", 19)
	xp(regular, models.XPLevel, "level:57:3", 18)

	must(db.Table("reports").Insert(ctx,
		db.Values{"question_id": questions[0].ID, "user_id": returned.ID, "reason": "wrong", "created_at": at(19, 15, 0)},
		db.Values{"question_id": questions[1].ID, "user_id": returned.ID, "reason": "wrong", "created_at": at(18, 15, 0)},
	))
	ai := func(when time.Time, tokens int) {
		must(db.Table("ai_requests").Insert(ctx, db.Values{
			"purpose": "explain", "provider": "groq", "model": "m", "ok": true, "tokens": tokens, "created_at": when,
		}))
	}
	ai(at(19, 10, 0), 1000)
	ai(at(19, 23, 59), 500)
	ai(at(18, 10, 0), 9000)
}

func TestMetricsMeasureEachSuccessMeasureForADay(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(at(20, 9, 0))
	fillSubject(t, client, "ssc_phy", 4)
	returned := client.Create(factories.Student)
	idle := client.Create(factories.Student)
	newcomer := client.Create(factories.Student)
	regular := client.Create(factories.Student)
	staff := client.Create(factories.SuperAdmin)
	ctx := client.Context()
	seedMetrics(t, ctx, returned, idle, newcomer, regular, staff)

	m, err := actions.MeasureDay(ctx, dayOn(19))
	if err != nil {
		t.Fatal(err)
	}
	want := actions.MetricDay{
		Day: dayOn(19), NewStudents: 1, Cohort7: 2, Returned7: 1, ActiveStudents: 3, WeeklyActive: 3, Streak7: 1,
		Answers: 4, StrongMoves: 1, Reports: 1, AICalls: 2, AITokens: 1500,
	}
	if m != want {
		t.Fatalf("measures for 19 December:\n got %+v\nwant %+v", m, want)
	}

	// The day before: only the regular student was active, and nobody has a full week yet.
	m, err = actions.MeasureDay(ctx, dayOn(18))
	if err != nil {
		t.Fatal(err)
	}
	if m.ActiveStudents != 1 || m.WeeklyActive != 1 || m.Streak7 != 0 || m.Answers != 0 || m.StrongMoves != 1 || m.AITokens != 9000 {
		t.Fatalf("measures for 18 December: %+v", m)
	}
}

func TestTheSuccessDashboardShowsWeeklyMeasures(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(at(20, 9, 0))
	fillSubject(t, client, "ssc_phy", 4)
	returned := client.Create(factories.Student)
	idle := client.Create(factories.Student)
	newcomer := client.Create(factories.Student)
	regular := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	ctx := client.Context()
	seedMetrics(t, ctx, returned, idle, newcomer, regular, admin)

	client.ActingAs(&reviewer).Get("/admin/success").AssertForbidden()
	client.ActingAs(&reviewer).From("/admin").Post("/admin/metric-runs", url.Values{}).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/success").AssertOK().AssertInertia("Admin/Success").AssertPropMissing("weeks.0")

	// The first run fills eight weeks, up to yesterday.
	client.ActingAs(&admin).From("/admin/success").Post("/admin/metric-runs", url.Values{}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "metrics.recalculated", "user_id": admin.ID})
	client.AssertDatabaseCount("metrics_daily", actions.MetricsBackfill)
	client.AssertDatabaseHas("metrics_daily", db.Values{"day": dayOn(19), "answers": 4, "streak7": 1})

	form := url.Values{"taka_per_million": {"2000"}}
	client.ActingAs(&reviewer).From("/admin/success").Put("/admin/success", form).AssertForbidden()
	client.ActingAs(&admin).From("/admin/success").Put("/admin/success", url.Values{"taka_per_million": {"-1"}}).AssertRedirectBackWithErrors("taka_per_million")
	client.ActingAs(&admin).From("/admin/success").Put("/admin/success", form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.ai_cost_updated", "user_id": admin.ID})

	weeks, err := actions.MetricWeeks(ctx, 8, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if len(weeks) != 8 {
		t.Fatalf("got %d weeks, want 8", len(weeks))
	}
	w := weeks[0]
	if !w.To.Equal(dayOn(19)) || !w.From.Equal(dayOn(13)) || w.Days != 7 {
		t.Fatalf("latest week runs %s to %s over %d days", w.From, w.To, w.Days)
	}
	near := func(name string, got *float64, want float64) {
		t.Helper()
		if got == nil || *got < want-0.001 || *got > want+0.001 {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	if w.NewStudents != 1 || w.WeeklyActive != 3 || w.Answers != 4 || w.StrongMoves != 2 || w.AICalls != 3 {
		t.Errorf("latest week: %+v", w)
	}
	// Both joined on the 12th; the 19th is their day 7 and one came back.
	near("return rate", w.ReturnRate, 50)
	near("streak share", w.StreakShare, 100.0/3)
	// 4 answers over 9 active student-days (the regular student 7, the other two 1 each).
	near("answers per student per day", w.AnswersPerStudent, 4.0/9)
	near("reports per 1,000 answers", w.ReportsPer1000, 2*1000.0/4)
	near("AI calls per student", w.AICallsPerStudent, 1)
	near("AI cost per student", w.AICostPerStudent, 10500.0/1_000_000*2000/3)

	client.ActingAs(&admin).Get("/admin/success").AssertOK().AssertProp("weeks.0.new_students", 1).AssertProp("takaPerMillion", 2000)
	client.ActingAs(&admin).Get("/admin").AssertOK().AssertProp("success.answers", 4)
	client.ActingAs(&reviewer).Get("/admin").AssertOK().AssertPropMissing("success")
}
