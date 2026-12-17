// Package savedresults keeps the results a student checked, including board results they read on the boards' site.
package savedresults

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Title   string `json:"title"`
	Roll    string `json:"roll"`
	Outcome string `json:"outcome"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Roll, rule.Required, rule.Max(20)),
		rule.Field(&f.Outcome, rule.Required, rule.Max(200)),
	)
}

// Store saves a result the student read elsewhere, such as their GPA from the board's site.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	saved := models.SavedResult{UserID: models.CurrentUser(r).ID, Title: form.Title, Roll: form.Roll, Outcome: form.Outcome}
	if err := model.Create(r, &saved); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Saved to My results.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	saved, err := model.FromRoute[models.SavedResult](r, "saved")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.OwnSavedResult(&saved)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &saved); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Removed from My results.")

	return web.Back()
}
