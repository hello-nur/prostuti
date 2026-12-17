// Package devlogins signs in without Google or a password. It exists only when APP_ENV=local and DEV_LOGIN=true, for trying the site on your own computer.
package devlogins

import (
	"strings"

	"go.laravel.com/auth/social"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

type DevLogin struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (f *DevLogin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	if !services.From(r).DevLogin {
		return web.Abort(404)
	}

	form, err := r.Validate[DevLogin]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(form.Email)
	user, err := actions.FindOrCreateUser(r, &social.Profile{
		Provider:      "dev",
		ID:            email,
		Name:          form.Name,
		Email:         email,
		EmailVerified: true,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Login(r, user, true, "dev"); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/dashboard")
}
