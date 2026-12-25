// Package battleplayers seats an invited student in a battle.
package battleplayers

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/battles"
	"app/models"
)

// Join takes the seat, for the website and the app.
func Join(r *web.Request, user *models.User) (*models.Battle, *web.Response) {
	battle, err := battles.Own(r, user)
	if err != nil {
		return nil, web.Fail(err)
	}
	if err := actions.JoinBattle(r, user, &battle); err != nil {
		return nil, battles.Refuse(err)
	}

	return &battle, nil
}

func Store(r *web.Request) *web.Response {
	battle, resp := Join(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.RedirectRoute("battles.show", "battle", battle.ID)
}
