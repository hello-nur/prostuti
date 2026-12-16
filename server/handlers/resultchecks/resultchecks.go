// Package resultchecks checks a roll number against a published result and keeps the check in My results.
package resultchecks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Check struct {
	Roll string `json:"roll"`
}

func (f *Check) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Roll, rule.Required, rule.Regex(`^\d{4,10}$`)))
}

func Store(r *web.Request) *web.Response {
	source, err := model.Query[models.ResultSource]().WhereEq("status", models.ExamPublished).FromRoute(r, "result")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Check]()
	if err != nil {
		return web.Fail(err)
	}
	if source.RollsCount == 0 {
		return web.Invalid("roll", "This result has no roll list here. Use the official link.")
	}

	outcome, err := actions.CheckRoll(r, models.CurrentUser(r), &source, form.Roll)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "check", map[string]any{"result_id": source.ID, "roll": form.Roll, "outcome": outcome})

	return web.Back()
}
