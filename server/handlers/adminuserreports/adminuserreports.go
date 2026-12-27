// Package adminuserreports lets moderators act on students' reports about other students: warn, block or dismiss.
package adminuserreports

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

// Row is one reported student with the open reports about them.
type Row struct {
	ReportedID int64   `json:"reported_id" db:"reported_id"`
	Name       string  `json:"name" db:"name"`
	Blocked    bool    `json:"blocked" db:"blocked"`
	Reports    int     `json:"reports" db:"reports"`
	Reporters  int     `json:"reporters" db:"reporters"`
	Places     *string `json:"places" db:"places"`
	Reasons    *string `json:"reasons" db:"reasons"`
	Warnings   int     `json:"warnings" db:"warnings"`
}

// Open lists the students this staff member looks after who have open reports, the most reported first.
func Open(ctx context.Context, page pagination.Page) (*pagination.Paginator[Row], error) {
	where, args, err := actions.StudentsWithin(ctx, permissions.StudentsEdit, "r.reported_id")
	if err != nil {
		return nil, err
	}
	if where != "" {
		where = " and " + where
	}
	total, err := db.SelectOne[int](ctx, "select cast(count(distinct r.reported_id) as integer) from user_reports r where r.status = ?"+where,
		append([]any{models.UserReportOpen}, args...)...)
	if err != nil {
		return nil, err
	}
	rows, err := db.Select[Row](ctx, `select r.reported_id, u.name, u.blocked_at is not null as blocked,
			cast(count(*) as integer) as reports, cast(count(distinct r.user_id) as integer) as reporters,
			string_agg(distinct nullif(r.place, ''), ', ') as places,
			string_agg(nullif(r.reason, ''), ' · ') as reasons,
			cast((select count(*) from user_reports w where w.reported_id = r.reported_id and w.status = ?) as integer) as warnings
		from user_reports r join users u on u.id = r.reported_id
		where r.status = ?`+where+` group by r.reported_id, u.name, u.blocked_at order by reports desc, r.reported_id limit ? offset ?`,
		append(append([]any{models.UserReportWarned, models.UserReportOpen}, args...), page.Size, page.Offset())...)
	if err != nil {
		return nil, err
	}

	return pagination.New(rows, total, page), nil
}

type Decision struct {
	Action string `json:"action"`
	Note   string `json:"note"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, rule.In("warn", "block", "dismiss")),
		rule.Field(&f.Note, rule.Max(300)),
	)
}

// Update acts on every open report about the student in the route: a warning goes to their inbox, a block stops their
// account, and dismiss closes the reports.
func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	target, err := models.StudentTarget(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	if !me.Can(r, permissions.StudentsEdit, target) {
		return web.Fail(auth.DenyAsNotFound())
	}
	status := map[string]string{"warn": models.UserReportWarned, "block": models.UserReportBlocked, "dismiss": models.UserReportDismissed}[form.Action]

	switch form.Action {
	case "block":
		if err := actions.MayActOn(r, &user, permissions.StudentsBlock); err != nil {
			return web.Fail(err)
		}
		if err := actions.SetBlocked(r, &user, true); err != nil {
			return actions.Refused("action", err)
		}
	case "warn":
		if err := actions.MayActOn(r, &user, permissions.StudentsEdit); err != nil {
			return web.Fail(err)
		}
		if err := actions.WarnStudent(r, user.ID, form.Note); err != nil {
			return web.Fail(err)
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.CloseUserReports(ctx, user.ID, me.ID, status); err != nil {
			return err
		}

		return actions.AuditIn(ctx, r, "user_report."+status, "user", user.ID, map[string]any{"note": form.Note})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"warn": user.Name + " warned.", "block": user.Name + " blocked.", "dismiss": "Reports dismissed.",
	}[form.Action])

	return web.Back()
}
