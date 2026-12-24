// Package bookpages gives one page of a textbook as a small PDF file of its own, from our own copy.
package bookpages

import (
	"errors"
	"io/fs"
	"net/http"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

type Query struct {
	Version string `json:"version"`
	// Copy names the file the page is wanted from, so that a browser never mixes the pages of two editions.
	Copy string `json:"copy"`
}

func (q *Query) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Version, rule.Required, rule.In(models.StudyVersions...)),
		rule.Field(&q.Copy, rule.Required),
	)
}

func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := strconv.Atoi(r.PathValue("page"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	copy, err := catalog.BookCopy(r, subject, query.Version)
	if err != nil {
		return web.Fail(err)
	}
	if copy == "" || copy != query.Copy {
		return web.Abort(http.StatusNotFound)
	}
	pdf, err := storage.Get(r, catalog.BookPage(subject, query.Version, copy, page))
	if errors.Is(err, fs.ErrNotExist) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(pdf)).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Cache-Control", "private, max-age=2592000, immutable")
}
