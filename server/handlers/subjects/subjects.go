package subjects

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}

	chapters, err := catalog.SubjectChapters(r, []int64{subject.ID})
	if err != nil {
		return web.Fail(err)
	}

	cards, err := catalog.SubjectCards(r, subject.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Subjects/Show", inertia.Props{
		"subject":  subject,
		"chapters": chapters,
		"cards":    cards,
	})
}
