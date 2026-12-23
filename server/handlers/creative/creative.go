// Package creative lets students practise creative questions (CQ) with the model answer of each part.
package creative

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

// perPage is how many questions the page loads at once: a whole chapter in most subjects, so a student can jump
// between its questions without waiting.
const perPage = 30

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

	var chapters []models.Chapter
	if chosen != nil {
		chapters, err = model.Query[models.Chapter]().WhereEq("subject_id", chosen.ID).OrderBy("number").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		chapters = models.ChaptersIn(user.Version(), chapters)
	}

	questions, err := catalog.LoadBody(catalog.CreativeQuestions(user.Version(), ids, filters)).
		// Questions the student has not answered yet come first, so there is something new on top.
		OrderByRaw("exists (select 1 from cq_answers ca where ca.question_id = questions.id and ca.user_id = ?)", user.ID).
		OrderBy("chapter_id").
		OrderByDesc("id").
		Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	saved, err := catalog.Bookmarked(r, user.ID, catalog.QuestionIDs(questions.Items()))
	if err != nil {
		return web.Fail(err)
	}

	results, err := catalog.WrittenResults(r, user.ID, catalog.QuestionIDs(questions.Items()))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Creative/Index", inertia.Props{
		"questions": questions.WithQueryString().Map(func(q models.Question) catalog.StudyCard { return catalog.Card(r, q, saved) }),
		"results":   results,
		"per_page":  perPage,
		"subjects":  subjects,
		"subject":   chosen,
		"chapters":  chapters,
		"filters":   filters,
		"reasons":   models.ReportReasons,
	})
}
