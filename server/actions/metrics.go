package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// MetricDay is one Bangladesh day of success measures, as the nightly job stores it in metrics_daily.
type MetricDay struct {
	Day            time.Time `json:"day" db:"day"`
	NewStudents    int       `json:"new_students" db:"new_students"`
	Cohort7        int       `json:"cohort7" db:"cohort7"`
	Returned7      int       `json:"returned7" db:"returned7"`
	ActiveStudents int       `json:"active_students" db:"active_students"`
	WeeklyActive   int       `json:"weekly_active" db:"weekly_active"`
	Streak7        int       `json:"streak7" db:"streak7"`
	Answers        int       `json:"answers" db:"answers"`
	StrongMoves    int       `json:"strong_moves" db:"strong_moves"`
	Reports        int       `json:"reports" db:"reports"`
	AICalls        int       `json:"ai_calls" db:"ai_calls"`
	AITokens       int64     `json:"ai_tokens" db:"ai_tokens"`
}

const metricColumns = `day, new_students, cohort7, returned7, active_students, weekly_active, streak7, answers,
	strong_moves, reports, ai_calls, ai_tokens`

// MetricsBackfill is how many days the first run fills in, so a new dashboard shows eight weeks at once.
const MetricsBackfill = 56

// RecordMetrics stores the success measures for the last seven finished days, or the last eight weeks on the first
// run. Earlier days are worked out again because the app syncs offline answers late. It runs nightly.
func RecordMetrics(ctx context.Context) error {
	days := 7
	stored, err := db.Select[struct {
		N int `db:"n"`
	}](ctx, `select cast(count(*) as integer) as n from metrics_daily`)
	if err != nil {
		return fmt.Errorf("count metrics: %w", err)
	}
	if stored[0].N == 0 {
		days = MetricsBackfill
	}

	yesterday := Today(ctx).AddDate(0, 0, -1)
	for i := days - 1; i >= 0; i-- {
		if err := RecordMetricsFor(ctx, yesterday.AddDate(0, 0, -i)); err != nil {
			return err
		}
	}

	return nil
}

// RecordMetricsFor works out one day's measures and saves them, replacing any row the day had.
func RecordMetricsFor(ctx context.Context, day time.Time) error {
	m, err := MeasureDay(ctx, day)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	_, err = db.Exec(ctx, `insert into metrics_daily (day, new_students, cohort7, returned7, active_students, weekly_active,
			streak7, answers, strong_moves, reports, ai_calls, ai_tokens, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		on conflict (day) do update set new_students = excluded.new_students, cohort7 = excluded.cohort7,
			returned7 = excluded.returned7, active_students = excluded.active_students,
			weekly_active = excluded.weekly_active, streak7 = excluded.streak7, answers = excluded.answers,
			strong_moves = excluded.strong_moves, reports = excluded.reports, ai_calls = excluded.ai_calls,
			ai_tokens = excluded.ai_tokens, updated_at = excluded.updated_at`,
		m.Day, m.NewStudents, m.Cohort7, m.Returned7, m.ActiveStudents, m.WeeklyActive, m.Streak7, m.Answers,
		m.StrongMoves, m.Reports, m.AICalls, m.AITokens, now, now)
	if err != nil {
		return fmt.Errorf("save metrics: %w", err)
	}

	return nil
}

// startOf is the moment a Bangladesh day begins, in UTC as the database stores it.
func startOf(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, Dhaka).UTC()
}

// activeSQL lists the students active on each day from ? to ?: answering a question on the website or app, or earning
// XP (which also counts answers the app synced later).
const activeSQL = `select distinct x.user_id, x.day from (
		select a.user_id, cast(aa.answered_at + interval '6 hours' as date) as day
			from attempt_answers aa join attempts a on a.id = aa.attempt_id
			where aa.answered_at >= ? and aa.answered_at < ?
		union all
		select user_id, day from xp_events where day >= ? and day <= ?
	) x join users u on u.id = x.user_id where u.role = ?`

// MeasureDay works out one Bangladesh day's measures from the source tables.
func MeasureDay(ctx context.Context, day time.Time) (MetricDay, error) {
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	m := MetricDay{Day: day}
	from, to := startOf(day), startOf(day.AddDate(0, 0, 1))
	weekStart := day.AddDate(0, 0, -6)

	type pair struct {
		UserID int64     `db:"user_id"`
		Day    time.Time `db:"day"`
	}
	pairs, err := db.Select[pair](ctx, activeSQL, startOf(weekStart), to, weekStart, day, models.StudentRole)
	if err != nil {
		return m, fmt.Errorf("load active days: %w", err)
	}
	daysOf := map[int64]int{}
	activeOn := map[int64]bool{}
	for _, p := range pairs {
		daysOf[p.UserID]++
		if p.Day.Equal(day) {
			activeOn[p.UserID] = true
		}
	}
	m.WeeklyActive = len(daysOf)
	m.ActiveStudents = len(activeOn)
	for _, n := range daysOf {
		if n >= 7 {
			m.Streak7++
		}
	}

	// The day-7 cohort: students who joined on the day a week before.
	type joined struct {
		ID int64 `db:"id"`
	}
	cohort, err := db.Select[joined](ctx, `select id from users where role = ? and created_at >= ? and created_at < ?`,
		models.StudentRole, startOf(day.AddDate(0, 0, -7)), startOf(day.AddDate(0, 0, -6)))
	if err != nil {
		return m, fmt.Errorf("load day-7 cohort: %w", err)
	}
	m.Cohort7 = len(cohort)
	for _, u := range cohort {
		if activeOn[u.ID] {
			m.Returned7++
		}
	}

	type counts struct {
		NewStudents int   `db:"new_students"`
		Answers     int   `db:"answers"`
		StrongMoves int   `db:"strong_moves"`
		Reports     int   `db:"reports"`
		AICalls     int   `db:"ai_calls"`
		AITokens    int64 `db:"ai_tokens"`
	}
	rows, err := db.Select[counts](ctx, `select
			(select cast(count(*) as integer) from users where role = ? and created_at >= ? and created_at < ?) as new_students,
			(select cast(count(*) as integer) from attempt_answers aa join attempts a on a.id = aa.attempt_id
				join users u on u.id = a.user_id
				where u.role = ? and aa.answered_at >= ? and aa.answered_at < ?) as answers,
			(select cast(count(distinct (user_id, split_part(ref, ':', 2))) as integer) from xp_events
				where kind = ? and day = ? and (ref like '%:' || ? or ref like '%:' || ?)) as strong_moves,
			(select cast(count(*) as integer) from reports where created_at >= ? and created_at < ?) as reports,
			(select cast(count(*) as integer) from ai_requests where created_at >= ? and created_at < ?) as ai_calls,
			(select cast(coalesce(sum(tokens), 0) as bigint) from ai_requests where provider in ('groq', 'gemini') and created_at >= ? and created_at < ?) as ai_tokens`,
		models.StudentRole, from, to,
		models.StudentRole, from, to,
		models.XPLevel, day, fmt.Sprint(models.Strong), fmt.Sprint(models.Mastered),
		from, to, from, to, from, to)
	if err != nil {
		return m, fmt.Errorf("count measures: %w", err)
	}
	c := rows[0]
	m.NewStudents, m.Answers, m.StrongMoves, m.Reports, m.AICalls, m.AITokens = c.NewStudents, c.Answers, c.StrongMoves, c.Reports, c.AICalls, c.AITokens

	return m, nil
}

// MetricWeek is seven days of measures, as the dashboard shows them.
type MetricWeek struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// Days is how many of the seven days have a stored row.
	Days        int `json:"days"`
	NewStudents int `json:"new_students"`
	// ReturnRate is the share, in percent, of students who joined a week before each day and came back on that day.
	ReturnRate *float64 `json:"return_rate"`
	// WeeklyActive is the students active on any day of the week; StreakShare is the percent of them active every day.
	WeeklyActive int      `json:"weekly_active"`
	StreakShare  *float64 `json:"streak_share"`
	// AnswersPerStudent is the questions answered per active student per day.
	AnswersPerStudent *float64 `json:"answers_per_student"`
	Answers           int      `json:"answers"`
	StrongMoves       int      `json:"strong_moves"`
	ReportsPer1000    *float64 `json:"reports_per_1000"`
	AICalls           int      `json:"ai_calls"`
	AITokens          int64    `json:"ai_tokens"`
	AICallsPerStudent *float64 `json:"ai_calls_per_student"`
	// AICostPerStudent is the estimated AI cost in taka per weekly active student.
	AICostPerStudent *float64 `json:"ai_cost_per_student"`
}

func ratio(n, d float64) *float64 {
	if d == 0 {
		return nil
	}
	v := n / d

	return &v
}

// MetricWeeks groups the stored days into weeks ending on the latest stored day, newest first.
func MetricWeeks(ctx context.Context, weeks int, takaPerMillion float64) ([]MetricWeek, error) {
	latest, err := db.Select[MetricDay](ctx, "select "+metricColumns+" from metrics_daily order by day desc limit 1")
	if err != nil {
		return nil, fmt.Errorf("load metrics: %w", err)
	}
	if len(latest) == 0 {
		return []MetricWeek{}, nil
	}
	end := latest[0].Day
	rows, err := db.Select[MetricDay](ctx, "select "+metricColumns+" from metrics_daily where day > ? and day <= ? order by day",
		end.AddDate(0, 0, -7*weeks), end)
	if err != nil {
		return nil, fmt.Errorf("load metrics: %w", err)
	}
	byDay := map[string]MetricDay{}
	for _, d := range rows {
		byDay[d.Day.Format(time.DateOnly)] = d
	}

	out := make([]MetricWeek, 0, weeks)
	for w := range weeks {
		to := end.AddDate(0, 0, -7*w)
		week := MetricWeek{From: to.AddDate(0, 0, -6), To: to}
		var cohort, returned, activeDays int
		for i := range 7 {
			d, ok := byDay[to.AddDate(0, 0, -i).Format(time.DateOnly)]
			if !ok {
				continue
			}
			week.Days++
			week.NewStudents += d.NewStudents
			cohort += d.Cohort7
			returned += d.Returned7
			activeDays += d.ActiveStudents
			week.Answers += d.Answers
			week.StrongMoves += d.StrongMoves
			week.AICalls += d.AICalls
			week.AITokens += d.AITokens
		}
		if week.Days == 0 {
			continue
		}
		last := byDay[to.Format(time.DateOnly)]
		week.WeeklyActive = last.WeeklyActive
		var reports int
		for i := range 7 {
			reports += byDay[to.AddDate(0, 0, -i).Format(time.DateOnly)].Reports
		}
		week.ReturnRate = percent(returned, cohort)
		week.StreakShare = percent(last.Streak7, last.WeeklyActive)
		week.AnswersPerStudent = ratio(float64(week.Answers), float64(activeDays))
		week.ReportsPer1000 = ratio(float64(reports)*1000, float64(week.Answers))
		week.AICallsPerStudent = ratio(float64(week.AICalls), float64(week.WeeklyActive))
		week.AICostPerStudent = ratio(float64(week.AITokens)/1_000_000*takaPerMillion, float64(week.WeeklyActive))
		out = append(out, week)
	}

	return out, nil
}

func percent(n, d int) *float64 {
	return ratio(float64(n)*100, float64(d))
}
