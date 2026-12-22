// Package phoneverifications checks the code texted to a new student, when admins turned on SMS verification.
package phoneverifications

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Phone == nil || user.PhoneVerifiedAt != nil {
		return auth.RedirectIntended("/dashboard")
	}

	return inertia.Render("Auth/VerifyPhone", inertia.Props{"phone": *user.Phone})
}

type Code struct {
	Code string `json:"code"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Digits(6)))
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Phone == nil || user.PhoneVerifiedAt != nil {
		return auth.RedirectIntended("/dashboard")
	}

	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CheckPhoneCode(r, *user.Phone, form.Code)
	switch {
	case errors.Is(err, actions.ErrWrongCode), errors.Is(err, actions.ErrCodeExpired):
		return web.Invalid("code", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"phone_verified_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Your number is verified.")

	return auth.RedirectIntended("/dashboard")
}
