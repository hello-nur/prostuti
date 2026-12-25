// Package battlereadiness lets a student open themselves to battle invites from students who are not friends, for a while.
package battlereadiness

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/battles"
	"app/models"
)

type Form struct {
	Ready bool `json:"ready"`
}

// Save stores the choice, for the website and the app.
func Save(r *web.Request, user *models.User) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetBattleReady(r, user, form.Ready); err != nil {
		return battles.Refuse(err)
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	if resp := Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.Back()
}
