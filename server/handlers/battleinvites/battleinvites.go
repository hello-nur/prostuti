// Package battleinvites asks friends, and students who said they are ready, to join a battle.
package battleinvites

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/battles"
	"app/models"
)

type Form struct {
	UserID int64 `json:"user_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required))
}

// Invite asks one student, for the website and the app.
func Invite(r *web.Request, user *models.User) *web.Response {
	battle, err := battles.Hosted(r, user)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.InviteToBattle(r, user, &battle, form.UserID); err != nil {
		return battles.Refuse(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if resp := Invite(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.Back()
}
