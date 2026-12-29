// Package adminlab lets staff decide who gets the 3D lab and how often, and correct what its experiments say.
package adminlab

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// itemRow is an item with who checked it.
type itemRow struct {
	models.LabItem `json:",inline"`
	CheckedName    string `json:"checked_name"`
}

type experimentRow struct {
	models.LabExperiment `json:",inline"`
	Items                []itemRow `json:"items"`
}

type trackRow struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Level string `json:"level"`
}

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	experiments, err := model.Query[models.LabExperiment]().OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.LabItem]().With("checker").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]experimentRow, len(experiments))
	for i, e := range experiments {
		rows[i] = experimentRow{LabExperiment: e, Items: []itemRow{}}
		for _, item := range items {
			if item.LabExperimentID != e.ID {
				continue
			}
			row := itemRow{LabItem: item}
			if item.Checker != nil {
				row.CheckedName = item.Checker.Name
			}
			rows[i].Items = append(rows[i].Items, row)
		}
	}
	tracks, err := model.Query[models.Track]().With("level").OrderBy("level_id").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	groups := make([]trackRow, len(tracks))
	for i, t := range tracks {
		groups[i] = trackRow{Slug: t.Slug, Name: t.NameEn}
		if t.Level != nil {
			groups[i].Level = t.Level.NameEn
		}
	}

	return inertia.Render("Admin/Lab", inertia.Props{"lab": cfg.Lab, "names": settings.LabNames, "experiments": rows, "groups": groups})
}

type Form struct {
	settings.Lab `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	perDay := rule.Between(0, 1000)

	return validation.For(f,
		rule.Field(&f.Who, rule.Required, rule.In(settings.FeatureChoices...)),
		rule.Field(&f.FreePerDay, perDay), rule.Field(&f.PlusPerDay, perDay),
		rule.Field(&f.VisitorsPerDay, rule.Between(1, 100)),
		rule.Field(&f.Readings, rule.Between(3, 10)),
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
	before := cfg.Lab
	cfg.Lab.Who, cfg.Lab.FreePerDay, cfg.Lab.PlusPerDay = form.Who, form.FreePerDay, form.PlusPerDay
	cfg.Lab.Visitors, cfg.Lab.VisitorsPerDay = form.Visitors, form.VisitorsPerDay
	cfg.Lab.Readings = form.Readings
	cfg.Lab.Subjects = slices.Clone(before.Subjects)
	for i, s := range cfg.Lab.Subjects {
		at := slices.IndexFunc(form.Subjects, func(sent settings.LabSubject) bool { return sent.Key == s.Key })
		if at < 0 {
			continue
		}
		sent := form.Subjects[at]
		if sent.FreePerDay < 0 || sent.PlusPerDay < 0 || sent.FreePerDay > 1000 || sent.PlusPerDay > 1000 {
			return web.Invalid("subjects", "A limit is a number from 0 to 1000, where 0 is no limit.")
		}
		tracks, err := model.Query[models.Track]().WhereIn("slug", sent.Tracks).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		sent.Tracks = []string{}
		for _, t := range tracks {
			sent.Tracks = append(sent.Tracks, t.Slug)
		}
		cfg.Lab.Subjects[i] = sent
	}
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "lab.settings_updated", "settings", 0, map[string]any{"from": before, "to": cfg.Lab}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Lab settings saved.")

	return web.Back()
}
