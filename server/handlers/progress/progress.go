// Package progress shows a student how they are doing: accuracy per subject, weak chapters and mock test scores.
package progress

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := catalog.StudentProgress(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	mastery, err := actions.MasteryBySubject(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Progress/Show", inertia.Props{"progress": p, "weakAfter": catalog.WeakAfter, "mastery": mastery})
}
