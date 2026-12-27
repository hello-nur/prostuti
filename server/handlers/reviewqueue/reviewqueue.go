// Package reviewqueue is the reviewer's queue: questions waiting in review within their subjects, oldest first.
package reviewqueue

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/permissions"
)

type Filters struct {
	SubjectID int64 `json:"subject_id"`
}

type queued struct {
	models.Question
	ImageURL   *string             `json:"image_url"`
	Duplicates []actions.Duplicate `json:"duplicates"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	access, err := user.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.QuestionsPublish)

	q := model.Query[models.Question]().
		WhereEq("status", models.InReview).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		WithQuery("parts", func(q *model.Builder[models.CQPart]) *model.Builder[models.CQPart] { return q.OrderBy("part") }).
		With("subject", "chapter", "creator", "sources")
	if filters.SubjectID != 0 {
		q = q.WhereEq("subject_id", filters.SubjectID)
	}
	q = actions.InSubjectScope(q, "subject_id", scopes, everywhere)

	page, err := q.OrderBy("created_at").OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	duplicates, err := actions.DuplicatesOf(r, page.Items())
	if err != nil {
		return web.Fail(err)
	}

	subjects, err := actions.InSubjectScope(model.Query[models.Subject](), "id", scopes, everywhere).OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Review", inertia.Props{
		"questions": page.WithQueryString().Map(func(q models.Question) queued {
			return queued{Question: q, ImageURL: catalog.ImageURL(r, q.ImagePath), Duplicates: duplicates[q.ID]}
		}),
		"filters":  filters,
		"subjects": subjects,
		"credit":   user.ReviewerCredit,
	})
}
