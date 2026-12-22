// Package admincqmarking sets the AI marking of written creative answers: daily limits, its monthly budget and the
// rubric, with extra wording for some subjects.
package admincqmarking

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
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
	used, err := actions.CQMonthTokens(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := model.Query[models.Subject]().OrderBy("sort").OrderBy("name_en").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/CQMarking", inertia.Props{
		"marking": cfg.CQMarking, "defaults": settings.DefaultCQMarking(), "tokens_used": used, "subjects": subjects,
		"snap_per_day": cfg.SnapPerDay,
	})
}

type Form struct {
	settings.CQMarking `json:",inline"`
	// SnapPerDay is the "snap a question" daily limit, set on the same page as the other photo features.
	SnapPerDay int `json:"snap_per_day"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PerDay, rule.Between(0, 100)),
		rule.Field(&f.MonthlyTokens, rule.Between(0, 1_000_000_000)),
		rule.Field(&f.Rubric, rule.Required, rule.Max(4000)),
		rule.Field(&f.SnapPerDay, rule.Between(0, 100)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	clean := map[string]string{}
	for slug, text := range form.Subjects {
		if text = strings.TrimSpace(text); text != "" {
			if len(text) > 2000 {
				return web.Invalid("subjects", "Keep each subject's wording under 2000 characters.")
			}
			clean[slug] = text
		}
	}
	form.Subjects = clean
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	limits := func(c settings.Settings) map[string]any {
		return map[string]any{"marking": c.CQMarking, "snap_per_day": c.SnapPerDay}
	}
	old := limits(cfg)
	cfg.CQMarking, cfg.SnapPerDay = form.CQMarking, form.SnapPerDay
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.cq_marking_updated", "settings", 0, map[string]any{"from": old, "to": limits(cfg)}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Marking settings saved.")

	return web.Back()
}
