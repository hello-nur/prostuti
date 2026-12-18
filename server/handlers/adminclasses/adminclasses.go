// Package adminclasses is a teacher's own classes: open one, share its invite code, set assignments and follow each
// student's progress. Staff who approve teachers see every class.
package adminclasses

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/permissions"
)

// Visible is the classes the user may open: their own, or all for those who approve teachers.
func Visible(r *web.Request) (*model.Builder[models.Classroom], error) {
	user := models.CurrentUser(r)
	access, err := user.Access(r)
	if err != nil {
		return nil, err
	}
	query := model.Query[models.Classroom]()
	if !access.Can(permissions.TeachersApprove, models.Anywhere) {
		query = query.WhereEq("teacher_id", user.ID)
	}

	return query, nil
}

func Index(r *web.Request) *web.Response {
	query, err := Visible(r)
	if err != nil {
		return web.Fail(err)
	}
	classes, err := query.With("teacher").WithCount("members").OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Classes/Index", inertia.Props{"classes": classes})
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
	user := models.CurrentUser(r)
	class, err := actions.CreateClassroom(r, user.ID, form.Name)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "class.created", "classroom", class.ID, map[string]any{"name": class.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Class opened. Share the invite code "+class.InviteCode+" with your students.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	query, err := Visible(r)
	if err != nil {
		return web.Fail(err)
	}
	class, err := query.With("teacher").FromRoute(r, "class")
	if err != nil {
		return web.Fail(err)
	}
	assignments, err := model.Query[models.Assignment]().With("chapter", "subject").WhereEq("classroom_id", class.ID).OrderBy("due_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	students, err := actions.ClassProgress(r, &class, assignments)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := catalog.SubjectsWithChapters(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Classes/Show", inertia.Props{
		"classroom": class, "assignments": assignments, "students": students, "subjects": subjects, "kinds": models.AssignmentKinds,
	})
}

func Destroy(r *web.Request) *web.Response {
	query, err := Visible(r)
	if err != nil {
		return web.Fail(err)
	}
	class, err := query.FromRoute(r, "class")
	if err != nil {
		return web.Fail(err)
	}
	if class.TeacherID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}
	if err := model.Delete(r, &class); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "class.deleted", "classroom", class.ID, map[string]any{"name": class.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Class closed.")

	return web.Redirect("/admin/classes")
}
