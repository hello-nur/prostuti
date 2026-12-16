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
)

type Filters struct {
	District string `json:"district"`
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

	track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(r)
	if err != nil {
		return web.Fail(err)
	}

	district := ""
	if user.Student != nil && user.Student.District != nil {
		district = *user.Student.District
	}

	return inertia.Render("Leaderboard", inertia.Props{
		"ranks":        ranks,
		"mine":         mine,
		"track":        track,
		"filters":      filters,
		"districts":    profile.Districts,
		"my_district":  district,
		"week_started": actions.WeekStart(date.Now(r)),
	})
}
