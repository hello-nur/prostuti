package adminreports

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

type Filters struct {
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Status == "" {
		filters.Status = string(models.ReportOpen)
	}

	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.ReportsHandle)

	reports, err := actions.InQuestionScope(model.Query[models.Report](), "question_id", scopes, everywhere).
		WhereEq("status", filters.Status).
		WithQuery("question.options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		With("question.subject", "question.chapter", "user").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Reports/Index", inertia.Props{"reports": reports.WithQueryString(), "filters": filters})
}

type Resolution struct {
	Status string `json:"status"`
}

func (f *Resolution) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("fixed", "dismissed", "open")))
}

func Update(r *web.Request) *web.Response {
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.ReportsHandle)
	report, err := actions.InQuestionScope(model.Query[models.Report](), "question_id", scopes, everywhere).FromRoute(r, "report")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Resolution]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &report, db.Values{"status": form.Status, "resolved_by": models.CurrentUser(r).ID}); err != nil {
			return err
		}

		open, err := model.Query[models.Report]().WhereEq("question_id", report.QuestionID).WhereEq("status", models.ReportOpen).Count(ctx)
		if err != nil {
			return err
		}
		_, err = db.Table("questions").WhereEq("id", report.QuestionID).Update(ctx, db.Values{"report_count": open})

		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "report.resolved", "report", report.ID, map[string]any{"status": form.Status, "question_id": report.QuestionID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Report marked "+form.Status+".")

	return web.Back()
}
