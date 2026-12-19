// Package adminpublicpages lets admins switch the public pages search engines read on or off and word their titles.
package adminpublicpages

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/PublicPages", inertia.Props{"pages": cfg.Public, "defaults": settings.DefaultPublic()})
}

type Section struct {
	On          bool   `json:"on"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (f *Section) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(70)),
		rule.Field(&f.Description, rule.Required, rule.Max(170)),
	)
}

type Form struct {
	Learn    Section `json:"learn"`
	Routines Section `json:"routines"`
	// Circulars is optional so a form from before circulars existed still saves.
	Circulars *Section `json:"circulars"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f)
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
	old := cfg.Public
	cfg.Public = settings.PublicPages{Learn: settings.PublicSection(form.Learn), Routines: settings.PublicSection(form.Routines), Circulars: old.Circulars}
	if form.Circulars != nil {
		cfg.Public.Circulars = settings.PublicSection(*form.Circulars)
	}
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.public_pages_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Public}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Public pages saved.")

	return web.Back()
}
