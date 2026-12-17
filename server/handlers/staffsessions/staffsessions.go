// Package staffsessions signs staff in with their email and password.
package staffsessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/StaffLogin", nil)
}

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "staff-login:" + form.Email + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many tries. Wait a minute and try again."))
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil || !user.IsStaff() {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}
		if err := actions.Audit(r, "staff.sign_in_failed", "", 0, map[string]any{"email": form.Email}); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("email", "That email and password do not match a staff account.")
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	if err := actions.Login(r, user, form.Remember, "password"); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("admin.home")
}
