// Package admincommunity sets the daily challenge limit and the largest study group.
package admincommunity

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type Form struct {
	settings.Community `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChallengesPerDay, rule.Between(0, 100)),
		rule.Field(&f.GroupSize, rule.Required, rule.Between(2, 20)),
		rule.Field(&f.SchoolMinActive, rule.Between(1, 1000)),
		rule.Field(&f.BlockedWords, rule.Max(1000), rule.Each(rule.Required, rule.Max(60))),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Community
	cfg.Community = form.Community
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.community_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Community}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Limits saved.")

	return web.Back()
}
