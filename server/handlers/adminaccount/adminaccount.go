// Package adminaccount lets everyone who opens the admin panel change their own name, picture and sign-in email. Their
// number, password and two-factor have handlers of their own.
package adminaccount

import (
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profilephones"
	"app/look"
	"app/models"
	"app/services"
	"app/settings"
)

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Account", inertia.Props{
		"avatars":  look.Avatars,
		"smsOn":    cfg.SMSOn(),
		"newPhone": profilephones.Waiting(r),
		"email": map[string]any{
			"on": cfg.EmailOn(), "confirmed": user.EmailVerifiedAt != nil, "locked": actions.IsOwner(r, user),
		},
	})
}

type Form struct {
	Name       string `json:"name"`
	AvatarIcon string `json:"avatar_icon"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), actions.NameRule),
		rule.Field(&f.AvatarIcon, rule.Required, rule.In(append([]string{look.NoAvatar}, look.Avatars...)...)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	old := user.Name
	values := db.Values{"name": form.Name, "avatar_icon": form.AvatarIcon}
	if form.AvatarIcon == look.NoAvatar {
		values["avatar_icon"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "account.updated", "user", user.ID, map[string]any{"from": old, "to": form.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Your details are saved.")

	return web.Back()
}

type EmailForm struct {
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
}

func (f *EmailForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
	)
}

// UpdateEmail changes the email a staff member signs in with.
func UpdateEmail(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	// ADMIN_EMAILS on the server names the owners by email, so the panel can neither move an owner off that list nor
	// let anyone else onto it.
	if actions.IsOwner(r, user) {
		return web.Invalid("email", "This email is set as the owner on the server, so it cannot be changed here.")
	}
	if !user.HasPassword() {
		return web.Invalid("email", "Add a password first, then change your email.")
	}
	form, err := r.Validate[EmailForm]()
	if err != nil {
		return web.Fail(err)
	}
	if user.Email != nil && strings.EqualFold(*user.Email, form.Email) {
		return web.Invalid("email", "This is already your email.")
	}
	taken, err := model.Query[models.User]().WhereEq("email", form.Email).WhereNe("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken || slices.Contains(services.From(r).AdminEmails, form.Email) {
		return web.Invalid("email", "This email already has an account.")
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	old := user.Email
	if err := model.Update(r, user, db.Values{"email": form.Email, "email_verified_at": nil}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "account.email_changed", "user", user.ID, map[string]any{"from": old, "to": form.Email}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Your new email is saved. Sign in with it from now on.")
	if cfg.EmailOn() {
		if err := auth.SendVerificationLink(r, user); err != nil {
			// The email is changed already, and a new link can be sent from the page.
			r.Report(err)
		}
	}

	return web.Back()
}
