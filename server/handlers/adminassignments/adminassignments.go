// Package adminassignments lets a teacher set and remove assignments for their class.
package adminassignments

import (
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminclasses"
	"app/handlers/adminroutines"
	"app/models"
)

func ownClass(r *web.Request) (models.Classroom, *web.Response) {
	query, err := adminclasses.Visible(r)
	if err != nil {
		return models.Classroom{}, web.Fail(err)
	}
	class, err := query.FromRoute(r, "class")
	if err != nil {
		return class, web.Fail(err)
	}
	if class.TeacherID != models.CurrentUser(r).ID {
		return class, web.Abort(http.StatusForbidden)
	}

	return class, nil
}

type Form struct {
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	SubjectID *int64 `json:"subject_id"`
	ChapterID *int64 `json:"chapter_id"`
	Count     int    `json:"count"`
	Minutes   *int   `json:"minutes"`
	DueAt     string `json:"due_at"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.AssignmentKinds...)),
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.SubjectID, rule.When(f.Kind != models.AssignChapter, rule.Required), rule.When(f.SubjectID != nil, model.Exists[models.Subject]())),
		rule.Field(&f.ChapterID, rule.When(f.Kind == models.AssignChapter, rule.Required), rule.When(f.ChapterID != nil, model.Exists[models.Chapter]())),
		rule.Field(&f.Count, rule.Between(1, 200)),
		rule.Field(&f.Minutes, rule.When(f.Kind == models.AssignMock, rule.Required), rule.When(f.Minutes != nil, rule.Between(1, 300))),
		rule.Field(&f.DueAt, rule.Required, rule.DateFormat(adminroutines.LocalTime)),
	)
}

func Store(r *web.Request) *web.Response {
	class, resp := ownClass(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	due, _ := time.ParseInLocation(adminroutines.LocalTime, form.DueAt, actions.Dhaka)
	a := models.Assignment{ClassroomID: class.ID, Kind: form.Kind, Title: form.Title, SubjectID: form.SubjectID,
		ChapterID: form.ChapterID, Count: max(form.Count, 1), Minutes: form.Minutes, DueAt: due}
	if a.Kind != models.AssignMock {
		a.Minutes = nil
	}
	if err := model.Create(r, &a); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "assignment.created", "assignment", a.ID, map[string]any{"class_id": class.ID, "title": a.Title, "due_at": due}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Assignment set.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	class, resp := ownClass(r)
	if resp != nil {
		return resp
	}
	a, err := model.Query[models.Assignment]().WhereEq("classroom_id", class.ID).FromRoute(r, "assignment")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &a); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "assignment.deleted", "assignment", a.ID, map[string]any{"class_id": class.ID, "title": a.Title}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Assignment removed.")

	return web.Back()
}
