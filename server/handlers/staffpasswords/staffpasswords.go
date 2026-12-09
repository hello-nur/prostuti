// Package staffpasswords lets an admin give a staff member who forgot their password a temporary one.
package staffpasswords

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminstaff"
	"app/models"
)

type Temporary struct {
	Password string `json:"password"`
}

func (f *Temporary) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, adminstaff.TemporaryPassword...))
}

// Store replaces the password, which signs the staff member out everywhere, and makes them choose a new one at their next sign-in.
func Store(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().WhereNe("role", models.StudentRole).FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Invalid("password", "Change your own password from your profile.")
	}

	form, err := r.Validate[Temporary]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &user, db.Values{"password": hashed, "must_change_password": true}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "staff.password_reset", "user", user.ID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Temporary password set. "+user.Name+" must choose a new one when they sign in.")

	return web.Back()
}
