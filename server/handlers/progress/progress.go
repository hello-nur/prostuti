// Package progress shows a student how they are doing: accuracy per subject, weak chapters and mock test scores.
package progress

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/lang"
	"app/models"
	"app/settings"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := catalog.StudentProgress(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	mastery, err := actions.MasteryBySubject(r, user)
	if err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rules := map[string]int{
		"strong_score":    cfg.Study.StrongScore,
		"mastered_score":  cfg.Study.MasteredScore,
		"mastery_answers": max(cfg.Study.MasteryAnswers, 1),
		"mastery_days":    max(cfg.Study.MasteryDays, 1),
	}

	titles := make([]*string, len(p.Tests))
	for i := range p.Tests {
		titles[i] = &p.Tests[i].Title
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), titles...); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Progress/Show", inertia.Props{
		"progress":  p,
		"weakAfter": catalog.WeakAfter,
		"mastery":   mastery,
		"rules":     rules,
	})
}
