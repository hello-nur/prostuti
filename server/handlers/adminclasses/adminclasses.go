// Package adminclasses shows staff who approve teachers every class, its homework and its students. Teachers run their
// own classes in the teacher panel.
package adminclasses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	classes, err := model.Query[models.Classroom]().With("teacher").WithCount("members").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Classes/Index", inertia.Props{"classes": classes})
}

func Show(r *web.Request) *web.Response {
	class, err := model.Query[models.Classroom]().With("teacher").FromRoute(r, "class")
	if err != nil {
		return web.Fail(err)
	}
	assignments, err := model.Query[models.Assignment]().With("chapter", "subject").WhereEq("classroom_id", class.ID).
		OrderByDesc("due_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	homework, err := actions.HomeworkSummaries(r, assignments.Items(), lang.Of(r))
	if err != nil {
		return web.Fail(err)
	}
	students, err := actions.ClassProgress(r, &class)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Classes/Show", inertia.Props{"classroom": class, "homework": pagination.New(homework, assignments.Total(), r.Page(20)), "students": students})
}
