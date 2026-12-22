// Package languages saves the one language a person reads Prostuti in.
package languages

import (
	"go.laravel.com/cookie"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type Form struct {
	Language string `json:"language"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Language, rule.Required, rule.In(lang.Languages...)))
}

// Update saves the choice on the account when signed in, and in this browser either way so the sign-in pages keep it.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); user != nil {
		if err := model.Update(r, user, db.Values{"language": form.Language}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back().WithCookie(cookie.Forever(lang.Cookie, form.Language))
}
