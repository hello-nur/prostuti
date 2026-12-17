// Package adminbookmarks shows staff the questions they saved, such as ones the AI wrote, ready to print as a PDF.
package adminbookmarks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/bookmarks"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	marks, err := bookmarks.Saved(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Saved/Index", inertia.Props{"bookmarks": marks})
}
