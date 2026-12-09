// Package adminchapters shows content managers the whole syllabus tree and lets them add or rename chapters.
package adminchapters

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.OrderBy("sort").WithQuery("subjects", func(q *model.Builder[models.Subject]) *model.Builder[models.Subject] {
				return q.OrderBy("subject_track.sort")
			})
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	subjects, err := model.Query[models.Subject]().
		WithQuery("chapters", func(q *model.Builder[models.Chapter]) *model.Builder[models.Chapter] {
			return q.OrderBy("number").WithCount("questions").WithQuery("topics", func(q *model.Builder[models.Topic]) *model.Builder[models.Topic] {
				return q.OrderBy("name").WithCount("questions")
			})
		}).
		WithCount("questions").
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Syllabus", inertia.Props{"levels": levels, "subjects": subjects})
}

type ChapterForm struct {
	SubjectID int64  `json:"subject_id"`
	Name      string `json:"name"`
}

func (f *ChapterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SubjectID, rule.Required, model.Exists[models.Subject]()),
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ChapterForm]()
	if err != nil {
		return web.Fail(err)
	}

	last, err := model.Query[models.Chapter]().WhereEq("subject_id", form.SubjectID).Max[*int64](r, "number")
	if err != nil {
		return web.Fail(err)
	}
	next := 1
	if last != nil {
		next = int(*last) + 1
	}

	chapter := models.Chapter{SubjectID: form.SubjectID, Number: next, Name: form.Name}
	if err := model.Create(r, &chapter); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.chapter_added", "chapter", chapter.ID, map[string]any{"subject_id": form.SubjectID, "name": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Chapter added.")

	return web.Back()
}

type Rename struct {
	Name string `json:"name"`
}

func (f *Rename) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(200)))
}

func Update(r *web.Request) *web.Response {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Rename]()
	if err != nil {
		return web.Fail(err)
	}

	before := chapter.Name
	if err := model.Update(r, &chapter, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.chapter_renamed", "chapter", chapter.ID, map[string]any{"from": before, "to": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Chapter renamed.")

	return web.Back()
}
