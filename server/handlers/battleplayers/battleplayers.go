// Package battleplayers takes a seat in a battle, by its code or by accepting an invite.
package battleplayers

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/battles"
	"app/models"
)

type Form struct {
	Code string `json:"code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(12)))
}

// Join takes the seat, for the website and the app.
func Join(r *web.Request, user *models.User) (*models.Battle, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	battle, err := actions.JoinBattleByCode(r, user, strings.ToUpper(strings.TrimSpace(form.Code)))
	if err != nil {
		return nil, battles.Refuse(err)
	}

	return battle, nil
}

func Store(r *web.Request) *web.Response {
	battle, resp := Join(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.RedirectRoute("battles.show", "battle", battle.ID)
}
