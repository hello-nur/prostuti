package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	track, subjects, err := catalog.TrackSubjects(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}

	recent, err := model.Query[models.Attempt]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stats, err := catalog.StudentStats(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"track":    track,
		"subjects": subjects,
		"recent":   recent,
		"stats":    stats,
	})
}
