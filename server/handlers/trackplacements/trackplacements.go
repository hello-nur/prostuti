// Package trackplacements sets the size and time of a group's placement test.
package trackplacements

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

type Placement struct {
	Count   int `json:"placement_count"`
	Minutes int `json:"placement_minutes"`
}

func (f *Placement) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Count, rule.Required, rule.Between(5, 100)),
		rule.Field(&f.Minutes, rule.Required, rule.Between(2, 60)),
	)
}

func Update(r *web.Request) *web.Response {
	track, err := model.FromRoute[models.Track](r, "track")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Placement]()
	if err != nil {
		return web.Fail(err)
	}
	before := Placement{Count: track.PlacementCount, Minutes: track.PlacementMinutes}
	if err := model.Update(r, &track, db.Values{"placement_count": form.Count, "placement_minutes": form.Minutes}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.placement_updated", "track", track.ID, map[string]any{"from": before, "to": form}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Placement test saved.")

	return web.Back()
}
