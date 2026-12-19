// Package adminsuccess shows the weekly success measures, compares the two groups of each A/B switch, and sets the AI
// price behind the cost estimate.
package adminsuccess

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
	"app/settings"
)

// Weeks is how many weeks the page shows.
const Weeks = 8

func Index(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	weeks, err := actions.MetricWeeks(r, Weeks, cfg.AITakaPerMillion)
	if err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.Experiment]().OrderByDesc("active").OrderByDesc("id").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	experiments := make([]actions.ExperimentResult, len(list))
	for i, e := range list {
		if experiments[i], err = actions.CompareExperiment(r, e); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Admin/Success", inertia.Props{
		"weeks":          weeks,
		"experiments":    experiments,
		"takaPerMillion": cfg.AITakaPerMillion,
		"canEditCost":    models.CurrentUser(r).Can(r, permissions.SettingsEdit, models.Anywhere),
	})
}

type Form struct {
	TakaPerMillion float64 `json:"taka_per_million"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TakaPerMillion, rule.Between(0, 1_000_000)))
}

// Update saves the price of a million AI tokens.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.AITakaPerMillion
	cfg.AITakaPerMillion = form.TakaPerMillion
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.ai_cost_updated", "settings", 0, map[string]any{"from": old, "to": form.TakaPerMillion}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "AI price saved.")

	return web.Back()
}
