// Package battlestarts begins the countdown of a battle, once its host is ready.
package battlestarts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/battles"
	"app/models"
)

// Start begins the countdown, for the website and the app.
func Start(r *web.Request, user *models.User) *web.Response {
	battle, err := battles.Hosted(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.StartBattle(r, &battle); err != nil {
		return battles.Refuse(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if resp := Start(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.Back()
}
