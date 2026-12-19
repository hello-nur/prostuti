// Package quests shows a student's running quests with their progress, the badges they earned and pictures to share.
package quests

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/sharecards"
	"app/models"
)

// Data is the quests page, shared with the app's API.
func Data(r *web.Request, user *models.User) (map[string]any, error) {
	quests, err := actions.CheckQuests(r, user.ID)
	if err != nil {
		return nil, err
	}
	badges, err := actions.BadgesOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	list, err := actions.ShareCardsOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	cards, err := sharecards.Signed(r, user.ID, list)
	if err != nil {
		return nil, err
	}

	return map[string]any{"quests": quests, "badges": badges, "cards": cards}, nil
}

func Index(r *web.Request) *web.Response {
	data, err := Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Quests", inertia.Props(data))
}
