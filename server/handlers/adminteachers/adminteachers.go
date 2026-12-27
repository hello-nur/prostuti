// Package adminteachers lists teacher sign-ups for approval, with an overview of every class.
package adminteachers

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	applications, err := model.Query[models.TeacherApplication]().With("user", "school", "subject").
		OrderByRaw("case when status = 'pending' then 0 else 1 end").OrderByDesc("updated_at").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	type overview struct {
		Teacher     string `json:"teacher"`
		Classes     int    `json:"classes"`
		Students    int    `json:"students"`
		Assignments int    `json:"assignments"`
	}
	page := r.PageNamed("classes", 25)
	teachers, err := db.Table("classrooms").Select("teacher_id").Distinct().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	classes, err := db.Select[overview](r, `select u.name as teacher, cast(count(distinct c.id) as integer) as classes,
			cast(count(distinct m.user_id) as integer) as students,
			cast((select count(*) from assignments a join classrooms c2 on c2.id = a.classroom_id where c2.teacher_id = u.id) as integer) as assignments
		from classrooms c join users u on u.id = c.teacher_id left join classroom_members m on m.classroom_id = c.id
		group by u.id, u.name order by u.name, u.id limit ? offset ?`, page.Size, page.Offset())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Teachers", inertia.Props{
		"applications": applications.WithQueryString(), "overview": pagination.New(classes, teachers, page).WithQueryString(),
	})
}

type Form struct {
	Approve bool `json:"approve"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Approve))
}

func Update(r *web.Request) *web.Response {
	application, err := model.FromRoute[models.TeacherApplication](r, "teacher")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DecideTeacher(r, &application, models.CurrentUser(r).ID, form.Approve); err != nil {
		return web.Fail(err)
	}
	action := "teacher.rejected"
	if form.Approve {
		action = "teacher.approved"
	}
	if err := actions.Audit(r, action, "user", application.UserID, map[string]any{"school_id": application.SchoolID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}
