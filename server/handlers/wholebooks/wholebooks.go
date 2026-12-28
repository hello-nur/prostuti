// Package wholebooks shows a subject's whole textbook file, for a student who wants NCTB's own pages.
package wholebooks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/handlers/books"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}
	list, err := catalog.Books(r, subject, models.StudyVersion(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Books/Whole", inertia.Props{"subject": books.OnShelf(subject, list)})
}
