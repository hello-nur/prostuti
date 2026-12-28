// Package userlogins lets a Super admin look at the site as another user, and go back to their own account.
package userlogins

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().With("student").FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.LoginAs(r, &user); err != nil {
		for _, refusal := range []error{actions.ErrLoginAsYourself, actions.ErrLoginAsAdmin, actions.ErrLoginAsBlocked} {
			if errors.Is(err, refusal) {
				return web.Invalid("login_as", refusal.Error())
			}
		}
		return web.Fail(err)
	}

	if user.IsStaff() {
		return web.RedirectRoute("admin.home")
	}

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if actions.AdminBehind(r) == nil {
		return web.RedirectRoute("home")
	}
	name := models.CurrentUser(r).Name
	if err := actions.ReturnToAdmin(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "You are back in your own account. You were logged in as "+name+".")

	return web.RedirectRoute("admin.users.index")
}
