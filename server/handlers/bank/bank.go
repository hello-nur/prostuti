// Package bank shows past board and admission questions, filtered by subject, board and year.
package bank

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[catalog.BankFilters]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	_, subjects, err := catalog.TrackSubjects(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}
	ids, chosen := catalog.PickSubject(subjects, filters.Subject)

	years, err := catalog.BankYears(r, ids, filters.Board)
	if err != nil {
		return web.Fail(err)
	}

	questions, err := catalog.LoadBody(catalog.BankQuestions(user.Version(), ids, filters)).
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	saved, err := catalog.Bookmarked(r, user.ID, catalog.QuestionIDs(questions.Items()))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Bank/Index", inertia.Props{
		"questions": questions.WithQueryString().Map(func(q models.Question) catalog.StudyCard { return catalog.Card(r, q, saved) }),
		"subjects":  subjects,
		"subject":   chosen,
		"filters":   filters,
		"boards":    models.Boards,
		"years":     years,
		"reasons":   models.ReportReasons,
	})
}
