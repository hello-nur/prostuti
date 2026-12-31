// Package sessions signs students in with their mobile number or email and a password, and signs anyone out.
package sessions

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
	"app/publicpage"
	"app/seo"
	"app/services"
	"app/settings"
)

func Create(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	publicpage.Describe(r, "login", seo.About{Path: "/login"}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		return publicpage.Words{Heading: p.T("Sign in")}
	})

	return inertia.Render("Auth/Login", inertia.Props{
		"devLogin":     services.From(r).DevLogin,
		"googleLogin":  cfg.GoogleLogin && services.From(r).GoogleReady,
		"phoneLogin":   cfg.PhoneLogin,
		"registration": cfg.Registration,
	})
}

type Login struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Login, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	login := actions.LoginName(form.Login)
	if login == "" {
		return web.Invalid("login", "Enter your 11-digit mobile number, such as 01712345678, or your email.")
	}

	limit := rate.PerMinute(5)
	key := "login:" + login + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("login", "Too many tries. Wait a minute and try again."))
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, login, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}
		if err := actions.AuditFailedStaffSignIn(r, login, "password"); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("login", "That number or email and password do not match an account.")
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	if err := actions.Login(r, user, form.Remember, "password"); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
