// Package admincosts shows what Prostuti costs to run each day, by line, with the prices behind it and the sponsors
// credited on track pages.
package admincosts

import (
	"cmp"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/permissions"
	"app/settings"
)

// Days is how many finished days the page shows.
const Days = 14

func Index(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	yesterday := actions.Today(r).AddDate(0, 0, -1)
	costs, err := actions.DailyCosts(r, yesterday.AddDate(0, 0, -(Days-1)), yesterday, cfg)
	if err != nil {
		return web.Fail(err)
	}
	sponsors, err := model.Query[models.Sponsor]().OrderByDesc("active").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	link := catalog.MediaLinker(r)
	for i := range sponsors {
		if u := link(sponsors[i].LogoPath); u != nil {
			sponsors[i].Logo = *u
		}
	}
	tracks, err := model.Query[models.Track]().With("level").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	slices.SortStableFunc(tracks, func(a, b models.Track) int {
		if a.Level == nil || b.Level == nil {
			return 0
		}
		return cmp.Compare(a.Level.Sort, b.Level.Sort)
	})
	type option struct {
		Slug  string `json:"slug"`
		Name  string `json:"name"`
		Young bool   `json:"young"`
	}
	options := make([]option, len(tracks))
	for i, t := range tracks {
		options[i] = option{Slug: t.Slug, Name: t.NameEn}
		if t.Level != nil {
			options[i].Name = t.Level.NameEn + " · " + t.NameEn
			options[i].Young = t.Level.Slug == actions.YoungLevel
		}
	}

	names := map[string]string{}
	for _, service := range cfg.AllAI() {
		names[service.Key] = service.Title
	}

	return inertia.Render("Admin/Costs", inertia.Props{
		"costs":    costs,
		"aiNames":  names,
		"prices":   Form{AITakaPerMillion: cfg.AITakaPerMillion, SMSTaka: cfg.SMSTaka, ServerTakaPerMonth: cfg.ServerTakaPerMonth},
		"sponsors": sponsors,
		"tracks":   options,
		"canEdit":  models.CurrentUser(r).Can(r, permissions.SettingsEdit, models.Anywhere),
	})
}

type Form struct {
	AITakaPerMillion   float64 `json:"ai_taka_per_million"`
	SMSTaka            float64 `json:"sms_taka"`
	ServerTakaPerMonth float64 `json:"server_taka_per_month"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AITakaPerMillion, rule.Between(0, 1_000_000)),
		rule.Field(&f.SMSTaka, rule.Between(0, 100)),
		rule.Field(&f.ServerTakaPerMonth, rule.Between(0, 10_000_000)),
	)
}

// Update saves the prices behind the costs.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := Form{AITakaPerMillion: cfg.AITakaPerMillion, SMSTaka: cfg.SMSTaka, ServerTakaPerMonth: cfg.ServerTakaPerMonth}
	cfg.AITakaPerMillion, cfg.SMSTaka, cfg.ServerTakaPerMonth = form.AITakaPerMillion, form.SMSTaka, form.ServerTakaPerMonth
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.costs_updated", "settings", 0, map[string]any{"from": old, "to": form}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Prices saved.")

	return web.Back()
}
