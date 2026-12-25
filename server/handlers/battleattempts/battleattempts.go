// Package battleattempts hands a player their question sheet when the countdown ends.
package battleattempts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/battles"
	"app/lang"
	"app/models"
)

// Play starts or resumes the player's sheet, for the website and the app.
func Play(r *web.Request, user *models.User) (*models.Attempt, *web.Response) {
	battle, err := battles.Own(r, user)
	if err != nil {
		return nil, web.Fail(err)
	}
	attempt, err := actions.PlayBattle(r, user, &battle, lang.BanglaPage(r))
	if err != nil {
		return nil, battles.Refuse(err)
	}

	return attempt, nil
}

func Store(r *web.Request) *web.Response {
	attempt, resp := Play(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}
