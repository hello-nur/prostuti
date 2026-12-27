// Package adminielts is where staff run IELTS practice: how many Writing and Speaking questions each part has, the
// daily limits, who sees IELTS in the menu, and whether scoring works.
package adminielts

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
	"app/services"
	"app/settings"
)

// Limits are the IELTS settings staff change on this page.
type Limits struct {
	// IELTSPerDay is how many Writing answers a student may have scored a day; 0 turns Writing off.
	IELTSPerDay int `json:"ielts_per_day"`
	// SpeakingPerDay is how many Speaking tests a student may take a day; 0 turns Speaking off.
	SpeakingPerDay  int    `json:"speaking_per_day"`
	SpeakingSeconds int    `json:"speaking_seconds"`
	TranscribeModel string `json:"transcribe_model"`
	// IELTSForAll shows IELTS in the menu of every student from SSC up.
	IELTSForAll bool `json:"ielts_for_all"`
}

func limits(c settings.Settings) Limits {
	return Limits{IELTSPerDay: c.IELTSPerDay, SpeakingPerDay: c.SpeakingPerDay, SpeakingSeconds: c.SpeakingSeconds,
		TranscribeModel: c.TranscribeModel, IELTSForAll: c.IELTSForAll}
}

// use is how scoring went in the last seven days.
type use struct {
	Total  int `db:"total" json:"total"`
	Failed int `db:"failed" json:"failed"`
}

// group is the IELTS study group, which students can pick as their class once its chapters are filled.
type group struct {
	NameEn string `json:"name_en"`
	Active bool   `json:"active"`
	Gaps   int    `json:"gaps"`
}

func Index(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	parts, err := actions.IELTSParts(r)
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	week := date.Now(r).Add(-7 * 24 * time.Hour)
	uses := map[string]use{}
	for name, table := range map[string]string{"writing": "ielts_writings", "speaking": "ielts_speakings"} {
		rows, err := db.Select[use](r, `select cast(count(*) as integer) as total,
			cast(count(*) filter (where status = 'failed') as integer) as failed from `+table+` where created_at >= ?`, week)
		if err != nil {
			return web.Fail(err)
		}
		uses[name] = rows[0]
	}

	var ielts *group
	track, err := model.Query[models.Track]().WhereEq("slug", "ielts-academic").First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		gaps, err := actions.TrackGaps(r, cfg.CoverageTarget)
		if err != nil {
			return web.Fail(err)
		}
		ielts = &group{NameEn: track.NameEn, Active: track.Active, Gaps: gaps[track.ID]}
	}

	user := models.CurrentUser(r)
	can := func(p string) bool { return user.Can(r, p, models.Anywhere) }

	return inertia.Render("Admin/IELTS", inertia.Props{
		"parts": parts, "limits": limits(cfg), "uses": uses, "group": ielts,
		"ai": map[string]bool{"on": actions.StudyAIOn(r), "speech": cfg.AIServices().Groq.OwnKeys || client.GroqKey != ""},
		"can": map[string]bool{
			"add": can(permissions.QuestionsEdit), "load": can(permissions.QuestionsPublish),
			"limits": can(permissions.AISettings), "settings": can(permissions.SettingsEdit),
		},
	})
}

func (f *Limits) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IELTSPerDay, rule.Between(0, 50)),
		rule.Field(&f.SpeakingPerDay, rule.Between(0, 20)),
		rule.Field(&f.SpeakingSeconds, rule.Between(30, 180)),
		rule.Field(&f.TranscribeModel, rule.Required, rule.Max(100)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Limits]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	before := limits(cfg)
	cfg.IELTSPerDay, cfg.SpeakingPerDay, cfg.SpeakingSeconds = form.IELTSPerDay, form.SpeakingPerDay, form.SpeakingSeconds
	cfg.TranscribeModel, cfg.IELTSForAll = strings.TrimSpace(form.TranscribeModel), form.IELTSForAll
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.ielts_updated", "settings", 0, map[string]any{"from": before, "to": limits(cfg)}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IELTS settings saved.")

	return web.Back()
}
