// Package labtries counts the practices that students finish in the 3D lab.
package labtries

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// Form holds several practices because the app sends those done without internet together.
type Form struct {
	Tries []actions.LabTry `json:"tries"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tries, rule.Max(200)))
}

// Store answers with what is left today, for the website and the app.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	for _, try := range form.Tries {
		if err := actions.RecordLabTry(r, cfg.Lab, user, try); err != nil {
			return web.Fail(err)
		}
	}
	left, err := actions.LabLeft(r, cfg.Lab, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"left": left})
}
