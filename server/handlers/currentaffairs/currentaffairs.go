// Package currentaffairs shows job-exam students each month's current affairs, each with its own practice set.
package currentaffairs

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// SetSize is the length of a month's practice set.
const SetSize = 100

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	subjects, err := db.Select[int64](r, `select st.subject_id from subject_track st join tracks t on t.id = st.track_id where t.slug = ?`, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}
	topics, err := actions.CurrentAffairs(r, subjects)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CurrentAffairs", inertia.Props{"topics": topics, "setSize": SetSize})
}
