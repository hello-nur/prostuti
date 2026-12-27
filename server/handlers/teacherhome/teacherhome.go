// Package teacherhome is the first page of the teacher panel: the few things a teacher does, and how the latest homework
// is going.
package teacherhome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/teacherclasses"
	"app/lang"
	"app/models"
	"app/settings"
)

func Show(r *web.Request) *web.Response {
	classes, err := teacherclasses.Mine(r).WithCount("members").OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	latest, err := model.Query[models.Assignment]().With("chapter", "subject").
		WhereRaw("classroom_id in (select id from classrooms where teacher_id = ?)", models.CurrentUser(r).ID).
		OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	homework, err := actions.HomeworkSummaries(r, latest, lang.Of(r))
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := actions.BoardWaiting(r)
	if err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tools, err := actions.ToolsOf(r, cfg, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Home", inertia.Props{"offerPro": tools.Offer, "classes": classes, "homework": homework, "waiting": waiting})
}
