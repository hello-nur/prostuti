// Package trackswitches turns a group on for students once its content target is met, hides it, or opens a hidden one again.
package trackswitches

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type Switch struct {
	Active bool `json:"active"`
}

func (f *Switch) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Active))
}

func Update(r *web.Request) *web.Response {
	track, err := model.FromRoute[models.Track](r, "track")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Switch]()
	if err != nil {
		return web.Fail(err)
	}
	// Asking twice, such as from an old tab, changes nothing: a "hidden" entry in the log must mean the group was open.
	if form.Active == track.Active {
		return web.Back()
	}
	opened, err := actions.TracksOpenedBefore(r)
	if err != nil {
		return web.Fail(err)
	}
	if form.Active && !opened[track.ID] {
		cfg, err := settings.Get(r)
		if err != nil {
			return web.Fail(err)
		}
		gaps, err := actions.TrackGaps(r, cfg.CoverageTarget)
		if err != nil {
			return web.Fail(err)
		}
		if n, ok := gaps[track.ID]; !ok || n > 0 {
			return web.Invalid("active", fmt.Sprintf("%s has %d chapters below the target of %d published questions. Fill them first.",
				track.NameEn, max(n, 1), cfg.CoverageTarget))
		}
	}
	if err := model.Update(r, &track, db.Values{"active": form.Active}); err != nil {
		return web.Fail(err)
	}
	action := actions.TrackHidden
	if form.Active {
		action = "track.opened"
	}
	if err := actions.Audit(r, action, "track", track.ID, map[string]any{"track": track.Slug}); err != nil {
		return web.Fail(err)
	}
	if form.Active {
		inertia.Flash(r, "toast", track.NameEn+" is now open to students.")
	} else {
		inertia.Flash(r, "toast", track.NameEn+" is hidden from students.")
	}

	return web.Back()
}
