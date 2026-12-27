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
	"app/catalog"
	"app/models"
	"app/settings"
)

func Index(r *web.Request) *web.Response {
	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.OrderBy("sort")
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	links, err := db.Select[struct {
		TrackID   int64
		SubjectID int64
	}](r, "select track_id, subject_id from subject_track order by track_id, sort")
	if err != nil {
		return web.Fail(err)
	}
	studied := map[int64][]int64{}
	for _, l := range links {
		studied[l.TrackID] = append(studied[l.TrackID], l.SubjectID)
	}

	open, err := r.Query[struct {
		SubjectID int64 `json:"subject"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	// Only the open subject's chapters are loaded: all of them, with their topics and cards, are over a megabyte.
	subjects, err := model.Query[models.Subject]().
		WithCount("chapters").
		WithQuery("chapters", func(q *model.Builder[models.Chapter]) *model.Builder[models.Chapter] {
			return q.WhereEq("subject_id", open.SubjectID).OrderBy("number").WithCount("questions").WithQuery("topics", func(q *model.Builder[models.Topic]) *model.Builder[models.Topic] {
				return q.OrderBy("name").WithCount("questions").With("card")
			})
		}).
		WithCount("questions").
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	link := catalog.MediaLinker(r)
	for i := range subjects {
		for j := range subjects[i].Chapters {
			topics := subjects[i].Chapters[j].Topics
			for k := range topics {
				t := &topics[k]
				t.Video = catalog.TopicVideo(link, t.VideoURL, t.VideoPath)
				if t.Card != nil {
					t.Card.Image = link(t.Card.ImagePath)
					t.Card.Video = t.Video
				}
			}
		}
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Syllabus", inertia.Props{"levels": levels, "studied": studied, "subjects": subjects, "open": open.SubjectID, "curricula": cfg.Curricula,
		"videoMB": cfg.Board.VideoMB})
}

type ChapterForm struct {
	SubjectID int64  `json:"subject_id"`
	Name      string `json:"name"`
	// Curriculum left empty follows the subject.
	Curriculum string `json:"curriculum"`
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

	subject, err := model.Find[models.Subject](r, form.SubjectID)
	if err != nil {
		return web.Fail(err)
	}
	if form.Curriculum == "" {
		form.Curriculum = subject.Curriculum
	}
	if ok, err := actions.AllowedCurriculum(r, form.Curriculum, subject.Curriculum); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Invalid("curriculum", "Pick a curriculum listed in Settings.")
	}

	last, err := model.Query[models.Chapter]().WhereEq("subject_id", form.SubjectID).Max[*int64](r, "number")
	if err != nil {
		return web.Fail(err)
	}
	next := 1
	if last != nil {
		next = int(*last) + 1
	}

	chapter := models.Chapter{SubjectID: form.SubjectID, Number: next, Name: form.Name, Curriculum: form.Curriculum}
	if err := model.Create(r, &chapter); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.chapter_added", "chapter", chapter.ID, map[string]any{"subject_id": form.SubjectID, "name": form.Name, "curriculum": form.Curriculum}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Chapter added.")

	return web.Back()
}

type Rename struct {
	Name string `json:"name"`
	// NameBn and NameEn are what the Bangla and the English version call the chapter. Left out they stay as they are;
	// empty means the version uses Name.
	NameBn validation.Sometimes[*string] `json:"name_bn"`
	NameEn validation.Sometimes[*string] `json:"name_en"`
	// Curriculum left empty keeps the chapter's current one.
	Curriculum string `json:"curriculum"`
	// Importance left out keeps the chapter's label.
	Importance validation.Sometimes[int] `json:"importance"`
}

func (f *Rename) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.NameBn, rule.Max(200)),
		rule.Field(&f.NameEn, rule.Max(200)),
		rule.Field(&f.Importance, rule.Between(0, 2)),
	)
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

	if form.Curriculum == "" {
		form.Curriculum = chapter.Curriculum
	}
	if ok, err := actions.AllowedCurriculum(r, form.Curriculum, chapter.Curriculum); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Invalid("curriculum", "Pick a curriculum listed in Settings.")
	}

	before := map[string]any{"name": chapter.Name, "name_bn": chapter.NameBn, "name_en": chapter.NameEn, "curriculum": chapter.Curriculum, "importance": chapter.Importance}
	after := map[string]any{"name": form.Name, "name_bn": form.NameBn, "name_en": form.NameEn, "curriculum": form.Curriculum, "importance": form.Importance}
	if err := model.Update(r, &chapter, db.Values(after)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.chapter_renamed", "chapter", chapter.ID, map[string]any{"from": before, "to": after}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Chapter saved.")

	return web.Back()
}
