// Package placements is the optional short test after sign-up that sets a student's first chapter levels.
package placements

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(r)
	if err != nil {
		return web.Fail(err)
	}
	var last *models.Attempt
	prev, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereEq("mode", models.Placement).Latest("id").First(r)
	switch {
	case err == nil:
		last = &prev
	case !db.IsNotFound(err):
		return web.Fail(err)
	}

	return inertia.Render("Placement", inertia.Props{"track": track, "last": last})
}

// Store starts a placement test, or reopens one still running.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	open, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereEq("mode", models.Placement).
		WhereNull("submitted_at").WhereGt("deadline_at", date.Now(r)).Latest("id").First(r)
	if err == nil {
		return web.RedirectRoute("attempts.show", "attempt", open.ID)
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	attempt, err := actions.StartPlacement(r, user)
	if errors.Is(err, actions.ErrNoPlacement) {
		lang.Flash(r, "error", "There are no questions for your group yet. · তোমার বিভাগে এখনো প্রশ্ন নেই।")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}
