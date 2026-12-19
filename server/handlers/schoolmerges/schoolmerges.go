// Package schoolmerges merges a duplicate school into the one to keep, moving its students across.
package schoolmerges

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	IntoID int64 `json:"into_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IntoID, rule.Required, model.Exists[models.School]()))
}

func Store(r *web.Request) *web.Response {
	school, err := model.FromRoute[models.School](r, "school")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.IntoID == school.ID {
		return web.Invalid("into_id", "Pick a different school to keep.")
	}
	moved, err := actions.MergeSchools(r, school.ID, form.IntoID)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "school.merged", "school", form.IntoID, map[string]any{"from": school.ID, "from_name": school.NameEn, "students": moved}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Merged. %d students moved.", moved))

	return web.Back()
}
