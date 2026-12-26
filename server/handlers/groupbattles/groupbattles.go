// Package groupbattles opens a live battle for the members of a study group.
package groupbattles

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/battles"
	"app/handlers/studygroups"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	group, resp := studygroups.Mine(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[battles.Form]()
	if err != nil {
		return web.Fail(err)
	}
	battle, err := actions.OpenGroupBattle(r, models.CurrentUser(r), &group, form.SubjectID)
	if errors.Is(err, actions.ErrNoQuestions) {
		return web.Invalid("subject_id", "There are no questions for this subject yet.")
	}
	if err != nil {
		return battles.Refuse(err)
	}
	if studygroups.IsApp(r) {
		return web.JSON(map[string]any{"id": battle.ID}).WithStatus(201)
	}

	return web.RedirectRoute("battles.show", "battle", battle.ID)
}
