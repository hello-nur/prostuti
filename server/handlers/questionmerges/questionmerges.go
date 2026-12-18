// Package questionmerges folds a duplicate question into the one that stays.
package questionmerges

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

type Merge struct {
	Into int64 `json:"into"`
}

func (f *Merge) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Into, rule.Required, model.Exists[models.Question]()))
}

// Store merges the question in the route into the one named in the form.
func Store(r *web.Request) *web.Response {
	duplicate, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Merge]()
	if err != nil {
		return web.Fail(err)
	}
	into, err := model.Find[models.Question](r, form.Into)
	if err != nil {
		return web.Fail(err)
	}
	if into.ID == duplicate.ID || into.ChapterID != duplicate.ChapterID {
		return web.Invalid("into", "Pick another question of the same chapter.")
	}
	for _, q := range []*models.Question{&duplicate, &into} {
		if err := auth.Authorize(r, models.ReviewQuestion(q)); err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.Merge(r, &duplicate, &into); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "question.merged", "question", duplicate.ID, map[string]any{"into": into.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Merged: the duplicate is rejected and its sources moved over.")

	return web.Back()
}
