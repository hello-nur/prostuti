// Package passwords lets staff choose their own password, including replacing one an admin gave them.
package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Password/Edit", inertia.Props{
		"hasPassword": user.HasPassword(),
		"mustChange":  user.MustChangePassword,
	})
}

// ChangePassword is for staff who already have a password, so someone at an unlocked computer cannot take over the account.
type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *ChangePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, newPassword(&f.CurrentPassword)...),
	)
}

// SetPassword is for staff who signed in with Google and have no password yet.
type SetPassword struct {
	Password string `json:"password"`
}

func (f *SetPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, newPassword(nil)...))
}

func newPassword(current *string) []validation.Rule {
	rules := []validation.Rule{rule.Required, rule.Min(10), hash.Password, rule.Confirmed}
	if current != nil {
		rules = append(rules, rule.Message(rule.Different(current), "Choose a password different from your current one."))
	}

	return rules
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var password string
	if user.HasPassword() {
		form, err := r.Validate[ChangePassword]()
		if err != nil {
			return web.Fail(err)
		}
		password = form.Password
	} else {
		form, err := r.Validate[SetPassword]()
		if err != nil {
			return web.Fail(err)
		}
		password = form.Password
	}

	if err := auth.UpdatePassword(r, password); err != nil {
		return web.Fail(err)
	}
	if user.MustChangePassword {
		if err := model.Update(r, user, db.Values{"must_change_password": false}); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.Audit(r, "password.changed", "user", user.ID, nil); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Password saved.")
	if user.IsStaff() {
		return web.RedirectRoute("admin.home")
	}

	return web.RedirectRoute("dashboard")
}
