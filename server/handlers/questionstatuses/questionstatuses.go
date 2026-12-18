// Package questionstatuses lets reviewers approve, hide or reject questions.
package questionstatuses

import (
	"fmt"

	"go.laravel.com/date"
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

type StatusChange struct {
	Status string  `json:"status"`
	IDs    []int64 `json:"ids"`
}

func (f *StatusChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("published", "hidden", "rejected", "review", "draft")),
		rule.Field(&f.IDs, rule.Required, rule.Max(200)),
	)
}

// Update changes the status of one or many questions at once.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[StatusChange]()
	if err != nil {
		return web.Fail(err)
	}

	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	// Reviewers limited to some subjects change only the questions in those subjects.
	scopes, everywhere := access.Scopes(permissions.QuestionsPublish)
	allowed, err := actions.InSubjectScope(model.Query[models.Question]().WhereIn("id", form.IDs), "subject_id", scopes, everywhere).Pluck[int64](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	form.IDs = allowed

	values := db.Values{"status": form.Status}
	if form.Status == string(models.Published) {
		values["reviewed_by"] = models.CurrentUser(r).ID
		values["reviewed_at"] = date.Now(r)
	}

	changed, err := model.Query[models.Question]().WhereIn("id", form.IDs).Update(r, values)
	if err != nil {
		return web.Fail(err)
	}

	if form.Status == string(models.Published) {
		_, err = db.Table("reports").
			WhereIn("question_id", form.IDs).
			WhereEq("status", models.ReportOpen).
			Update(r, db.Values{"status": models.ReportFixed, "resolved_by": models.CurrentUser(r).ID})
		if err != nil {
			return web.Fail(err)
		}
		_, err = db.Table("questions").WhereIn("id", form.IDs).Update(r, db.Values{"report_count": 0})
		if err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.Audit(r, "questions.status_changed", "", 0, map[string]any{"status": form.Status, "ids": form.IDs}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", statusMessage(changed, form.Status))

	return web.Back()
}

func statusMessage(n int64, status string) string {
	word := map[string]string{"published": "published", "hidden": "hidden", "rejected": "rejected", "review": "sent to review", "draft": "moved to drafts"}[status]
	if n == 1 {
		return "1 question " + word + "."
	}

	return fmt.Sprintf("%d questions %s.", n, word)
}
