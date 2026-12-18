// Package adminstudysettings lets admins tune the Daily Dose, XP points and streak freezes.
package adminstudysettings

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

	return inertia.Render("Admin/StudySettings", inertia.Props{"study": cfg.Study, "defaults": settings.DefaultStudy()})
}

type Form struct {
	settings.Study `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DailyCount, rule.Required, rule.Between(3, 50)),
		rule.Field(&f.ReviewShare, rule.Between(0, 100)),
		rule.Field(&f.XPCorrect, rule.Between(0, 1000)),
		rule.Field(&f.XPReview, rule.Between(0, 1000)),
		rule.Field(&f.XPDaily, rule.Between(0, 1000)),
		rule.Field(&f.XPMock, rule.Between(0, 1000)),
		rule.Field(&f.FreezeAfter, rule.Between(0, 60)),
		rule.Field(&f.MaxFreezes, rule.Between(0, 10)),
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
	old := cfg.Study
	cfg.Study = form.Study

	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.study_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Study}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Study settings saved.")

	return web.Back()
}
