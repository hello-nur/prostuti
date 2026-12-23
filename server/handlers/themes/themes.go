// Package themes saves whether a person sees Prostuti in light or dark.
package themes

import (
	"go.laravel.com/cookie"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/look"
	"app/models"
)

type Form struct {
	Theme string `json:"theme"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Theme, rule.Required, rule.In(look.Themes...)))
}

// Update saves the choice on the account when signed in, and in this browser either way so the sign-in pages keep it.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); user != nil {
		if err := model.Update(r, user, db.Values{"theme": form.Theme}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back().WithCookie(cookie.Forever(look.Cookie, form.Theme))
}
