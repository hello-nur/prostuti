// Package userpasswords sets a temporary password for any account from the Users screen.
package userpasswords

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminstaff"
	"app/models"
	"app/permissions"
)

type Temporary struct {
	Password string `json:"password"`
}

func (f *Temporary) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, adminstaff.TemporaryPassword...))
}

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MayActOn(r, &user, permissions.StudentsEdit); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Temporary]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetTemporaryPassword(r, &user, form.Password); err != nil {
		return actions.Refused("password", err)
	}

	inertia.Flash(r, "toast", "Temporary password set. "+user.Name+" must choose a new one when they sign in.")

	return web.Back()
}
