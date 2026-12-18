// Package userblocks blocks and unblocks accounts from the Users screen.
package userblocks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

func Store(r *web.Request) *web.Response {
	return set(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return set(r, false)
}

func set(r *web.Request, blocked bool) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MayActOn(r, &user, permissions.StudentsBlock); err != nil {
		return web.Fail(err)
	}
	if err := actions.SetBlocked(r, &user, blocked); err != nil {
		return actions.Refused("blocked", err)
	}

	word := "unblocked"
	if blocked {
		word = "blocked"
	}
	inertia.Flash(r, "toast", user.Name+" "+word+".")

	return web.Back()
}
