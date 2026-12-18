// Package duplicatedismissals keeps two alike questions apart once a reviewer decides both are wanted.
package duplicatedismissals

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Keep struct {
	Other int64 `json:"other"`
}

func (f *Keep) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Other, rule.Required, model.Exists[models.Question]()))
}

func Store(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ReviewQuestion(&question)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Keep]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.KeepApart(r, question.ID, form.Other, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "question.kept_apart", "question", question.ID, map[string]any{"other": form.Other}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kept both questions.")

	return web.Back()
}
