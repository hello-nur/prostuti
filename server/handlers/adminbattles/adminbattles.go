// Package adminbattles turns live quiz battles on or off and sets their limits.
package adminbattles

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
	settings.Battles `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PerDay, rule.Between(0, 100)),
		rule.Field(&f.MaxPlayers, rule.Required, rule.Between(2, 10)),
		rule.Field(&f.Questions, rule.Required, rule.Between(3, 30)),
		rule.Field(&f.SecondsPerQuestion, rule.Required, rule.Between(10, 180)),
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
	old := cfg.Battles
	cfg.Battles = form.Battles
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.battles_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Battles}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Battle rules saved.")

	return web.Back()
}
