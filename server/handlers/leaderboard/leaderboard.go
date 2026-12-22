// Package leaderboard ranks students in the same group by correct answers this week, nationwide or in one district.
package leaderboard

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profile"
	"app/models"
	"app/settings"
)

type Filters struct {
	District string `json:"district"`
	// View is "league" (the default) or "national", the weekly board of the whole group.
	View string `json:"view"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	ranks, mine, err := actions.WeeklyRanks(r, user.TrackSlug(), filters.District, user.ID, 50)
	if err != nil {
		return web.Fail(err)
	}
	if user.LevelSlug() == actions.YoungLevel {
		// Class 1–5 students see only their own place, never other children's names.
		ranks = []actions.RankRow{}
	}
	league, err := actions.LeagueStanding(r, user)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if league != nil && league.Members < cfg.Portal.LeagueMin {
		// A table of one or two students is no race, so a small league waits behind the national board.
		league = nil
	}
	if filters.View != "national" && league != nil {
		filters.View = "league"
	} else {
		filters.View = "national"
	}

	track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(r)
	if err != nil {
		return web.Fail(err)
	}

	district := ""
	if user.Student != nil && user.Student.District != nil {
		district = *user.Student.District
	}

	return inertia.Render("Leaderboard", inertia.Props{
		"league":       league,
		"ranks":        ranks,
		"mine":         mine,
		"track":        track,
		"filters":      filters,
		"districts":    profile.Districts,
		"my_district":  district,
		"week_started": actions.WeekStart(date.Now(r)),
	})
}
