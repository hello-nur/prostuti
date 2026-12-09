// Package questionimages adds or removes the picture or diagram of a question.
package questionimages

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Upload struct {
	Image *web.Upload `json:"image"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Image, rule.Required, rule.Image, rule.Max(2048)))
}

func Store(r *web.Request) *web.Response {
	question, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Image.Store(r, storage.Use("public"), "questions")
	if err != nil {
		return web.Fail(err)
	}
	old := question.ImagePath
	if err := model.Update(r, &question, db.Values{"image_path": path}); err != nil {
		return web.Fail(err)
	}
	if old != nil {
		_ = storage.Use("public").Delete(r, *old)
	}
	if err := actions.Audit(r, "question.image_added", "question", question.ID, map[string]any{"path": path}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Picture added.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	question, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}
	if question.ImagePath == nil {
		return web.Back()
	}

	path := *question.ImagePath
	if err := model.Update(r, &question, db.Values{"image_path": nil}); err != nil {
		return web.Fail(err)
	}
	_ = storage.Use("public").Delete(r, path)
	if err := actions.Audit(r, "question.image_removed", "question", question.ID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Picture removed.")

	return web.Back()
}

func editable(r *web.Request) (models.Question, error) {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return question, err
	}

	return question, auth.Authorize(r, models.EditQuestion(&question))
}
