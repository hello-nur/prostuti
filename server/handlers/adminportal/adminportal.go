// Package adminportal lets admins choose what students see in their menu and on Home.
package adminportal

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/lang"
	"app/look"
	"app/models"
	"app/portal"
	"app/settings"
)

// pageRow is a menu page with the open groups it is hidden from now.
type pageRow struct {
	portal.Page
	HiddenFrom []string `json:"hidden_from"`
}

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	open, err := catalog.OpenTracks(r)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := model.Query[models.Track]().With("level").WhereIn("slug", open).OrderBy("level_id").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	from := map[string][]string{}
	for _, t := range tracks {
		hidden, err := portal.Hidden(r, t.Slug)
		if err != nil {
			return web.Fail(err)
		}
		name := t.NameEn
		if t.Level != nil {
			name = t.Level.NameEn + " · " + t.NameEn
		}
		for _, path := range hidden {
			from[path] = append(from[path], name)
		}
	}
	rows := make([]pageRow, len(portal.Pages))
	shown := cfg.Portal
	shown.Pages = map[string]string{}
	for i, p := range portal.Pages {
		rows[i] = pageRow{Page: p, HiddenFrom: slices.Concat([]string{}, from[p.Path])}
		shown.Pages[p.Path] = portal.Mode(cfg.Portal, p.Path)
	}

	return inertia.Render("Admin/StudentPortal", inertia.Props{
		"portal": shown, "defaults": settings.DefaultPortal(), "pages": rows, "groups": len(tracks),
	})
}

type Form struct {
	settings.Portal `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.LeagueMin, rule.Between(1, 50)), rule.Field(&f.Language, rule.Required, rule.In(lang.Languages...)),
		rule.Field(&f.Theme, rule.In(look.Themes...)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	for field, w := range map[string]settings.Wording{
		"step_group": form.StepGroup, "step_placement": form.StepPlacement, "step_dose": form.StepDose, "step_school": form.StepSchool,
	} {
		if w.En == "" || w.Bn == "" || len(w.En) > 120 || len(w.Bn) > 360 {
			return web.Invalid(field, "Write a short text in both English and Bangla.")
		}
	}
	pages := map[string]string{}
	for path, mode := range form.Pages {
		if !slices.ContainsFunc(portal.Pages, func(p portal.Page) bool { return p.Path == path }) ||
			!slices.Contains([]string{settings.PageAuto, settings.PageShow, settings.PageHide}, mode) {
			return web.Invalid("pages", "Choose Automatic, Always show or Always hide for each page.")
		}
		if mode != settings.PageAuto {
			pages[path] = mode
		}
	}
	form.Pages = pages

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Portal
	cfg.Portal = form.Portal
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.portal_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Portal}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Student portal settings saved.")

	return web.Back()
}
