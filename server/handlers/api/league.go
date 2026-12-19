package api

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/quests"
	"app/models"
)

// League is the student's league this week: the upper part of the table, their own line, percentile and personal best.
// Class 1–5 students get no league.
func League(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	standing, err := actions.LeagueStanding(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"league": standing})
}

// Quests lists the student's running quests with progress, their badges and the pictures they can share.
func Quests(r *web.Request) *web.Response {
	data, err := quests.Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}
