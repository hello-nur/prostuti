// Package profilepasswords lets students change their password on their profile. Staff have their own page, with longer
// passwords: see passwords.
package profilepasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

// Change asks for the current password, so someone holding an unlocked phone cannot take over the account.
type Change struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed,
			rule.Message(rule.Different(&f.CurrentPassword), "Choose a password different from your current one.")),
	)
}

// First is for students who signed in with Google or a texted code and have no password yet.
type First struct {
	Password string `json:"password"`
}

func (f *First) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed))
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.IsStaff() {
		return web.RedirectRoute("password.edit")
	}

	var password string
	if user.HasPassword() {
		form, err := r.Validate[Change]()
		if err != nil {
			return web.Fail(err)
		}
		password = form.Password
	} else {
		form, err := r.Validate[First]()
		if err != nil {
			return web.Fail(err)
		}
		password = form.Password
	}
	if err := auth.UpdatePassword(r, password); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Password saved.")

	return web.Back()
}
