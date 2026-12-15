// Package admintopics lets content managers split chapters into topics that students can practise on their own.
package admintopics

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

type NewTopic struct {
	ChapterID int64  `json:"chapter_id"`
	Name      string `json:"name"`
}

func (f *NewTopic) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTopic]()
	if err != nil {
		return web.Fail(err)
	}

	exists, err := model.Query[models.Topic]().WhereEq("chapter_id", form.ChapterID).WhereEq("name", form.Name).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("name", "This chapter already has a topic with that name.")
	}

	topic := models.Topic{ChapterID: form.ChapterID, Name: form.Name}
	if err := model.Create(r, &topic); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.topic_added", "topic", topic.ID, map[string]any{"chapter_id": form.ChapterID, "name": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Topic added.")

	return web.Back()
}

type Rename struct {
	Name string `json:"name"`
}

func (f *Rename) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(200)))
}

func Update(r *web.Request) *web.Response {
	topic, err := model.FromRoute[models.Topic](r, "topic")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Rename]()
	if err != nil {
		return web.Fail(err)
	}

	before := topic.Name
	if err := model.Update(r, &topic, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.topic_renamed", "topic", topic.ID, map[string]any{"from": before, "to": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Topic renamed.")

	return web.Back()
}

// Destroy removes a topic; its questions stay in the chapter.
func Destroy(r *web.Request) *web.Response {
	topic, err := model.FromRoute[models.Topic](r, "topic")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &topic); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.topic_removed", "topic", topic.ID, map[string]any{"name": topic.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Topic removed. Its questions stay in the chapter.")

	return web.Back()
}
