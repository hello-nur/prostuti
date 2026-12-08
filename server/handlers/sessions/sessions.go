package sessions

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sociallogin"
	"app/services"
)

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{
		"devLogin": services.From(r).DevLogin,
	})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}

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

// Store signs in without Google. It exists only when APP_ENV=local and DEV_LOGIN=true, for trying the site on your own computer.
func Store(r *web.Request) *web.Response {
	if !services.From(r).DevLogin {
		return web.Abort(404)
	}

	form, err := r.Validate[DevLogin]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(form.Email)
	user, err := sociallogin.FindOrCreate(r, &social.Profile{
		Provider:      "dev",
		ID:            email,
		Name:          form.Name,
		Email:         email,
		EmailVerified: true,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/dashboard")
}
