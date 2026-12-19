// Package adminexperiments adds and changes A/B switches: a feature shown to a percentage of students. The success
// dashboard compares the two groups.
package adminexperiments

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

type Form struct {
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Notes   *string `json:"notes"`
	Percent int     `json:"percent"`
	Active  bool    `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(60), rule.Regex(`^[a-z][a-z0-9_]*$`)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.Percent, rule.Between(0, 100)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	taken, err := model.Query[models.Experiment]().WhereEq("key", form.Key).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("key", "Another switch has this key.")
	}
	e := models.Experiment{Key: form.Key, Name: form.Name, Notes: form.Notes, Percent: form.Percent, Active: form.Active}
	if err := model.Create(r, &e); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "experiment.created", "experiment", e.ID, map[string]any{"key": e.Key, "percent": e.Percent, "active": e.Active}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Switch added.")

	return web.Back()
}

// Update changes the name, notes, share and whether it runs. The key stays, so students keep their group.
func Update(r *web.Request) *web.Response {
	e, err := model.FromRoute[models.Experiment](r, "experiment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	before := map[string]any{"name": e.Name, "percent": e.Percent, "active": e.Active}
	if err := model.Update(r, &e, db.Values{"name": form.Name, "notes": form.Notes, "percent": form.Percent, "active": form.Active}); err != nil {
		return web.Fail(err)
	}
	after := map[string]any{"name": form.Name, "percent": form.Percent, "active": form.Active}
	if err := actions.Audit(r, "experiment.updated", "experiment", e.ID, map[string]any{"key": e.Key, "from": before, "to": after}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Switch saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	e, err := model.FromRoute[models.Experiment](r, "experiment")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &e); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "experiment.deleted", "experiment", e.ID, map[string]any{"key": e.Key}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Switch removed.")

	return web.Back()
}
