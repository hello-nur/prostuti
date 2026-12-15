// Package progress shows a student how they are doing: accuracy per subject, weak chapters and mock test scores.
package progress

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	p, err := catalog.StudentProgress(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Progress/Show", inertia.Props{"progress": p, "weakAfter": catalog.WeakAfter})
}
