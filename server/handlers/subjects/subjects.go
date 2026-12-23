package subjects

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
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

	if err := catalog.MarkReading(r, subject, chapters); err != nil {
		return web.Fail(err)
	}

	cards, err := catalog.SubjectCards(r, subject.ID)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, len(chapters))
	for i, c := range chapters {
		ids[i] = c.ID
	}
	levels, err := actions.ChapterLevels(r, models.CurrentUser(r).ID, ids)
	if err != nil {
		return web.Fail(err)
	}

	creative, err := catalog.CreativeCounts(r, subject.ID)
	if err != nil {
		return web.Fail(err)
	}

	_, others, err := catalog.TrackSubjects(r, models.CurrentUser(r).TrackSlug())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Subjects/Show", inertia.Props{
		"creative": creative,
		"mastery":  levels,
		"levels":   models.LevelNames,
		"subject":  subject,
		"subjects": others,
		"chapters": chapters,
		"cards":    cards,
	})
}
