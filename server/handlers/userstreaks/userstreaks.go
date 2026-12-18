// Package userstreaks lets support staff give back a streak a student lost through a fault.
package userstreaks

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

type Restore struct {
	Current int `json:"current"`
}

func (f *Restore) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Current, rule.Required, rule.Between(1, 3650)))
}

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MayActOn(r, &user, permissions.StudentsEdit); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Restore]()
	if err != nil {
		return web.Fail(err)
	}
	before, err := actions.StreakOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RestoreStreak(r, user.ID, form.Current); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "student.streak_restored", "user", user.ID, map[string]any{"from": before.Current, "to": form.Current}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%s's streak is back at %d days.", user.Name, form.Current))

	return web.Back()
}
