// Package successexports downloads the success measures as CSV for analysts. The measures are counts and rates for
// all students together: the files never hold a name, phone number, email or any one student's data.
package successexports

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/settings"
)

type Query struct {
	// Period is daily (one row a stored day) or weekly (the eight weeks on the success page).
	Period string `json:"period"`
	Weeks  int    `json:"weeks"`
}

func num(f *float64) string {
	if f == nil {
		return ""
	}

	return strconv.FormatFloat(*f, 'f', 2, 64)
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	if q.Period == "" {
		q.Period = "weekly"
	}
	if q.Period != "daily" && q.Period != "weekly" {
		return web.Invalid("period", "Pick daily or weekly.")
	}
	if q.Weeks == 0 {
		q.Weeks = 8
	}
	q.Weeks = min(max(q.Weeks, 1), 104)
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if q.Period == "daily" {
		rows, err := db.Select[actions.MetricDay](r, `select day, new_students, cohort7, returned7, active_students, weekly_active,
			streak7, answers, strong_moves, reports, ai_calls, ai_tokens from metrics_daily where day > ? order by day`,
			date.Now(r).AddDate(0, 0, -7*q.Weeks))
		if err != nil {
			return web.Fail(err)
		}
		_ = w.Write([]string{"day", "new_students", "cohort_7_days_ago", "returned_on_day_7", "active_students", "weekly_active",
			"active_all_7_days", "answers", "chapters_to_strong", "question_reports", "ai_calls", "ai_tokens"})
		for _, d := range rows {
			_ = w.Write([]string{d.Day.Format(time.DateOnly), fmt.Sprint(d.NewStudents), fmt.Sprint(d.Cohort7), fmt.Sprint(d.Returned7),
				fmt.Sprint(d.ActiveStudents), fmt.Sprint(d.WeeklyActive), fmt.Sprint(d.Streak7), fmt.Sprint(d.Answers),
				fmt.Sprint(d.StrongMoves), fmt.Sprint(d.Reports), fmt.Sprint(d.AICalls), fmt.Sprint(d.AITokens)})
		}
	} else {
		cfg, err := settings.Get(r)
		if err != nil {
			return web.Fail(err)
		}
		weeks, err := actions.MetricWeeks(r, q.Weeks, cfg.AITakaPerMillion)
		if err != nil {
			return web.Fail(err)
		}
		_ = w.Write([]string{"week_from", "week_to", "days", "new_students", "day_7_return_percent", "weekly_active",
			"seven_day_streak_percent", "answers", "answers_per_active_student", "chapters_to_strong", "reports_per_1000_answers",
			"ai_calls", "ai_calls_per_student", "ai_cost_taka_per_student"})
		for _, k := range weeks {
			_ = w.Write([]string{k.From.Format(time.DateOnly), k.To.Format(time.DateOnly), fmt.Sprint(k.Days), fmt.Sprint(k.NewStudents),
				num(k.ReturnRate), fmt.Sprint(k.WeeklyActive), num(k.StreakShare), fmt.Sprint(k.Answers), num(k.AnswersPerStudent),
				fmt.Sprint(k.StrongMoves), num(k.ReportsPer1000), fmt.Sprint(k.AICalls), num(k.AICallsPerStudent), num(k.AICostPerStudent)})
		}
	}
	w.Flush()
	if err := actions.Audit(r, "analytics.exported", "metrics", 0, map[string]any{"period": q.Period, "weeks": q.Weeks}); err != nil {
		return web.Fail(err)
	}
	name := fmt.Sprintf("prostuti-success-%s-%s.csv", q.Period, date.Now(r).In(actions.Dhaka).Format(time.DateOnly))

	return web.Text(buf.String()).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", `attachment; filename="`+name+`"`).
		WithHeader("Cache-Control", "no-store")
}
