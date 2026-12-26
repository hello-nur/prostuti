// Package panelcolors saves the color a student, teacher or admin picked for their panel.
package panelcolors

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/look"
	"app/models"
)

type Form struct {
	Color string `json:"color"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Color, rule.Required, rule.In(look.Colors...)))
}

// Update saves the choice on the account, so it is the same on every phone and computer.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, models.CurrentUser(r), db.Values{"panel_color": form.Color}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
