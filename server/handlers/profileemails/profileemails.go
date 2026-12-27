// Package profileemails adds or changes a student's email, where the link for a forgotten password goes.
package profileemails

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/settings"
)

type Form struct {
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	// The email is how the account is recovered, so whoever changes it must know the password.
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
	), nil
}

// Update saves the email and sends the link that confirms it.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// Staff sign in with their email, and an admin manages it.
	if user.IsStaff() || !cfg.EmailOn() {
		return web.Abort(403)
	}
	if !user.HasPassword() {
		return web.Invalid("email", "Add a password first, then add your email.")
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if user.Email != nil && strings.EqualFold(*user.Email, form.Email) && user.EmailVerifiedAt != nil {
		return web.Invalid("email", "This is already your email.")
	}
	taken, err := model.Query[models.User]().WhereEq("email", form.Email).WhereNe("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("email", "This email already has an account.")
	}
	if err := model.Update(r, user, db.Values{"email": form.Email, "email_verified_at": nil}); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "We sent a link to your email. Open it to confirm the address.")

	return web.Back()
}
