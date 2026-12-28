// Package notices is the students' notice board: exam dates, results and routine changes.
package notices

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Index lists the notices and marks them read, so the bell in the menu clears.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	seen := user.NoticesSeenAt

	notices, err := actions.VisibleNotices(user).OrderByDesc("pinned").Latest("published_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	if actions.AdminBehind(r) == nil {
		if err := model.Update(r, user, db.Values{"notices_seen_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Notices", inertia.Props{"notices": notices, "seen_at": seen})
}
