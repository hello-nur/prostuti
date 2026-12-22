// Package books shows the official textbooks of a student's subjects, apart from the chapters they read on the site.
package books

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

type shelf struct {
	Slug   string        `json:"slug"`
	NameEn string        `json:"name_en"`
	NameBn string        `json:"name_bn"`
	Icon   *string       `json:"icon"`
	Books  []models.Book `json:"books"`
}

func onShelf(s models.Subject, version string) shelf {
	return shelf{Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Icon: s.Icon, Books: s.Books(version)}
}

// Index lists the textbooks of the student's subjects.
func Index(r *web.Request) *web.Response {
	_, subjects, err := catalog.TrackSubjects(r, models.CurrentUser(r).TrackSlug())
	if err != nil {
		return web.Fail(err)
	}
	version := models.StudyVersion(r)
	list := []shelf{}
	for _, s := range subjects {
		if b := onShelf(s, version); len(b.Books) > 0 {
			list = append(list, b)
		}
	}

	return inertia.Render("Books/Index", inertia.Props{"subjects": list})
}

// Show opens one subject's textbook.
func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Books/Show", inertia.Props{"subject": onShelf(subject, models.StudyVersion(r))})
}
