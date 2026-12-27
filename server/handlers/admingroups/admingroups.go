// Package admingroups sets what students can do in study groups.
package admingroups

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type Form struct {
	settings.Groups `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Max, rule.Required, rule.Between(1, 20)),
		rule.Field(&f.PostsPerDay, rule.Between(0, 100)),
		rule.Field(&f.CommentsPerDay, rule.Between(0, 500)),
		rule.Field(&f.HideAfter, rule.Required, rule.Between(1, 20)),
		rule.Field(&f.PauseAfter, rule.Required, rule.Between(1, 20)),
		rule.Field(&f.PracticeQuestions, rule.Required, rule.Between(3, 30)),
		rule.Field(&f.PracticesPerDay, rule.Between(0, 50)),
		rule.Field(&f.PublicSize, rule.Required, rule.Between(2, 500)),
		rule.Field(&f.FilesPerPost, rule.Required, rule.Between(1, 10)),
		rule.Field(&f.FilesFree, rule.Between(0, 100)),
		rule.Field(&f.FilesPremium, rule.Between(0, 200)),
		rule.Field(&f.FileMBFree, rule.Required, rule.Between(1, settings.ChatMaxMB)),
		rule.Field(&f.FileMBPremium, rule.Required, rule.Between(1, settings.ChatMaxMB)),
		rule.Field(&f.FileDays, rule.Between(0, 365)),
		rule.Field(&f.Ready, rule.Required, rule.Max(30)),
		rule.Field(&f.WorryWords, rule.Max(300), rule.Each(rule.Required, rule.Max(60))),
		rule.Field(&f.HelpEn, rule.Required, rule.Max(1000)),
		rule.Field(&f.HelpBn, rule.Required, rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	for _, m := range form.Ready {
		if strings.TrimSpace(m.En) == "" || strings.TrimSpace(m.Bn) == "" || len([]rune(m.En)) > 200 || len([]rune(m.Bn)) > 200 {
			return web.Invalid("ready", "Every ready-made message needs English and Bangla, up to 200 letters each.")
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Groups
	cfg.Groups = form.Groups
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.groups_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Groups}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Study group rules saved.")

	return web.Back()
}
