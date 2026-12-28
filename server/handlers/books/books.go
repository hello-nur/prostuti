// Package books shows the student's textbooks on a shelf, and each one opened at its table of contents.
package books

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

// Shelf is a subject with its textbooks, the student's version first.
type Shelf struct {
	Slug   string        `json:"slug"`
	NameEn string        `json:"name_en"`
	NameBn string        `json:"name_bn"`
	Icon   *string       `json:"icon"`
	Books  []models.Book `json:"books"`
	// Chapters is how many chapters the book lists.
	Chapters int `json:"chapters"`
}

func OnShelf(s models.Subject, books []models.Book) Shelf {
	return Shelf{Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Icon: s.Icon, Books: books}
}

// shelves are the student's subjects that have a textbook.
func shelves(r *web.Request) ([]Shelf, error) {
	_, subjects, err := catalog.TrackSubjects(r, models.CurrentUser(r).TrackSlug())
	if err != nil {
		return nil, err
	}
	sizes, err := catalog.ContentsSizes(r, subjects)
	if err != nil {
		return nil, err
	}
	list := []Shelf{}
	for _, s := range subjects {
		if books := s.Books(models.StudyVersion(r)); len(books) > 0 {
			shelf := OnShelf(s, books)
			shelf.Chapters = sizes[s.ID]
			list = append(list, shelf)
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

// Show opens one subject's book at its chapters and lessons, with the student's other books to switch to.
func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}
	version := models.StudyVersion(r)
	chapters, err := catalog.Contents(r, subject, version)
	if err != nil {
		return web.Fail(err)
	}
	others, err := shelves(r)
	if err != nil {
		return web.Fail(err)
	}
	shelf := OnShelf(subject, subject.Books(version))
	shelf.Chapters = len(chapters)

	return inertia.Render("Books/Show", inertia.Props{"subject": shelf, "subjects": others, "chapters": chapters, "oneVersion": subject.OneVersion})
}
