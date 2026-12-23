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

func onShelf(s models.Subject, books []models.Book) shelf {
	return shelf{Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Icon: s.Icon, Books: books}
}

// shelves are the student's subjects that have a textbook.
func shelves(r *web.Request) ([]shelf, error) {
	_, subjects, err := catalog.TrackSubjects(r, models.CurrentUser(r).TrackSlug())
	if err != nil {
		return nil, err
	}
	list := []shelf{}
	for _, s := range subjects {
		if books := s.Books(models.StudyVersion(r)); len(books) > 0 {
			list = append(list, onShelf(s, books))
		}
	}

	return list, nil
}

// Index lists the textbooks of the student's subjects.
func Index(r *web.Request) *web.Response {
	list, err := shelves(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Books/Index", inertia.Props{"subjects": list})
}

// Show opens one subject's textbook, with the student's other books to switch to.
func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}
	books, err := catalog.Books(r, subject, models.StudyVersion(r))
	if err != nil {
		return web.Fail(err)
	}
	others, err := shelves(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Books/Show", inertia.Props{"subject": onShelf(subject, books), "subjects": others})
}
