// Package adminlabexperiments turns single experiments of the 3D lab on and off and picks who sees them.
package adminlabexperiments

import (
	"slices"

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
	NameEn string   `json:"name_en"`
	NameBn string   `json:"name_bn"`
	Stages []string `json:"stages"`
	On     bool     `json:"on"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(60)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(60)),
		rule.Field(&f.Stages, rule.Max(len(models.LabStages))),
	)
}

func Update(r *web.Request) *web.Response {
	experiment, err := model.FromRoute[models.LabExperiment](r, "lab_experiment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	stages := slices.DeleteFunc(slices.Clone(models.LabStages), func(s string) bool { return !slices.Contains(form.Stages, s) })
	before := map[string]any{"name": experiment.Name.V, "stages": experiment.Stages.V, "on": experiment.On}
	name := models.LabText{form.NameEn, form.NameBn}
	if err := model.Update(r, &experiment, db.Values{"name": db.JSON[models.LabText]{V: name}, "stages": db.JSON[[]string]{V: stages}, "on": form.On}); err != nil {
		return web.Fail(err)
	}
	after := map[string]any{"name": name, "stages": stages, "on": form.On}
	if err := actions.Audit(r, "lab.experiment_updated", "lab_experiment", experiment.ID, map[string]any{"from": before, "to": after}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Experiment saved.")

	return web.Back()
}
