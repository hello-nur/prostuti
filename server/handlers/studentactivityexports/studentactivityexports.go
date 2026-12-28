// Package studentactivityexports downloads one student's activity log as CSV.
package studentactivityexports

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminstudentactivity"
)

const clock = "2006-01-02 15:04:05"

func Show(r *web.Request) *web.Response {
	user, err := adminstudentactivity.Student(r)
	if err != nil {
		return web.Fail(err)
	}
	dates, err := r.Query[adminstudentactivity.Dates]()
	if err != nil {
		return web.Fail(err)
	}
	from, to := dates.Span(r, 30)
	log, err := actions.ActivityLog(r, user.ID, from, to)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	// Excel reads the Bangla right only with this mark at the start.
	buf.WriteString("\uFEFF")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"time_bangladesh", "until", "what", "title", "subject", "chapter", "questions", "marked", "right", "area"})
	for _, l := range log {
		until := ""
		if l.Until != nil {
			until = l.Until.In(actions.Dhaka).Format(clock)
		}
		title := l.LabelEn
		if title == "" {
			title = text(l.Title)
		}
		_ = w.Write([]string{l.At.In(actions.Dhaka).Format(clock), until, l.Kind, title, text(l.NameEn), text(l.Chapter),
			fmt.Sprint(l.Count), fmt.Sprint(l.Marked), fmt.Sprint(l.Right), text(l.Area)})
	}
	w.Flush()
	first, last := from.Format(time.DateOnly), to.Format(time.DateOnly)
	if err := actions.Audit(r, "student.activity_exported", "user", user.ID, map[string]any{"from": first, "to": last}); err != nil {
		return web.Fail(err)
	}

	return web.Text(buf.String()).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="prostuti-activity-%s-to-%s.csv"`, first, last)).
		WithHeader("Cache-Control", "no-store")
}

// text is a cell a spreadsheet shows as written: a title that starts like a formula gets a quote mark in front.
func text(s *string) string {
	if s == nil {
		return ""
	}
	if strings.ContainsAny((*s + " ")[:1], "=+-@") {
		return "'" + *s
	}

	return *s
}
