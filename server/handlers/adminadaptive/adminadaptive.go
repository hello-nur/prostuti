// Package adminadaptive shows the questions the nightly statistics flagged for reviewers, sets the thresholds, and
// switches adaptive Daily Dose picking on per group.
package adminadaptive

import (
	"slices"

	"go.laravel.com/db"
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

type Filters struct {
	Flag string `json:"flag"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Question]().With("subject", "chapter").WhereNotNull("stats_flag")
	if slices.Contains([]string{models.TooEasy, models.TooHard, models.StrongWrong}, filters.Flag) {
		q = q.WhereEq("stats_flag", filters.Flag)
	}
	flagged, err := q.OrderByRaw("discrimination asc nulls last").OrderByDesc("answered_count").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	counts, err := db.Select[struct {
		Flag  string `db:"stats_flag" json:"flag"`
		Count int    `db:"n" json:"count"`
	}](r, "select stats_flag, cast(count(*) as integer) as n from questions where stats_flag is not null group by stats_flag")
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := catalog.AllTracks(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	students, err := db.Table("abilities").CountDistinct(r, "user_id")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Adaptive", inertia.Props{
		"flagged": flagged.WithQueryString(), "counts": counts, "filters": filters, "tracks": tracks,
		"adaptive": cfg.Adaptive, "defaults": settings.DefaultAdaptive(), "students": students,
		"canManage": models.CurrentUser(r).Can(r, permissions.AdaptiveManage, models.Anywhere),
	})
}

type Form struct {
	settings.Adaptive `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MinAnswers, rule.Between(5, 10_000)),
		rule.Field(&f.TooEasy, rule.Between(0.5, 1)),
		rule.Field(&f.TooHard, rule.Between(0, 0.5)),
		rule.Field(&f.MinDiscrimination, rule.Between(-1, 0.5)),
		rule.Field(&f.Above, rule.Between(-1, 2)),
		rule.Field(&f.AbilityDays, rule.Between(7, 730)),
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
	before := cfg.Adaptive
	cfg.Adaptive = form.Adaptive
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.adaptive_updated", "settings", 0, map[string]any{"from": before, "to": cfg.Adaptive}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Adaptive settings saved.")

	return web.Back()
}

type Switch struct {
	Adaptive bool `json:"adaptive"`
}

func (f *Switch) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Adaptive))
}

// UpdateTrack switches adaptive Daily Dose picking on or off for one group.
func UpdateTrack(r *web.Request) *web.Response {
	track, err := model.FromRoute[models.Track](r, "track")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Switch]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &track, db.Values{"adaptive": form.Adaptive}); err != nil {
		return web.Fail(err)
	}
	action := "track.adaptive_off"
	if form.Adaptive {
		action = "track.adaptive_on"
	}
	if err := actions.Audit(r, action, "track", track.ID, map[string]any{"track": track.Slug}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}
