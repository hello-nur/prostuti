// Package teacherclasses is a teacher's own classes in the teacher panel: open one, share its code, and see its homework
// and students.
package teacherclasses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

// Mine is the classes the signed-in teacher opened.
func Mine(r *web.Request) *model.Builder[models.Classroom] {
	return model.Query[models.Classroom]().WhereEq("teacher_id", models.CurrentUser(r).ID)
}

func Index(r *web.Request) *web.Response {
	classes, err := Mine(r).WithCount("members").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Classes/Index", inertia.Props{"classes": classes})
}

type Form struct {
	Name string `json:"name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(80)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	class, err := actions.CreateClassroom(r, models.CurrentUser(r).ID, form.Name)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "class.created", "classroom", class.ID, map[string]any{"name": class.Name}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Class opened. Now give your students the code.")

	return web.RedirectRoute("teacher.classes.show", "class", class.ID)
}

func Show(r *web.Request) *web.Response {
	class, err := Mine(r).FromRoute(r, "class")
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

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Classes/Show", inertia.Props{
		"classroom": class, "homework": pagination.New(homework, assignments.Total(), r.Page(20)), "students": students, "chat_on": cfg.Chats.Teachers,
	})
}

func Destroy(r *web.Request) *web.Response {
	class, err := Mine(r).FromRoute(r, "class")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &class); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "class.deleted", "classroom", class.ID, map[string]any{"name": class.Name}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Class closed.")

	return web.RedirectRoute("teacher.classes.index")
}
