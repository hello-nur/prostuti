// Package teaching is the teacher sign-up: a signed-in user names their school and subject, and an admin approves them.
package teaching

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	application, err := model.Query[models.TeacherApplication]().With("school").WhereEq("user_id", user.ID).First(r)
	var mine *models.TeacherApplication
	if err == nil {
		mine = &application
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	subjects, err := model.Query[models.Subject]().OrderBy("sort").OrderBy("name_en").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teach", inertia.Props{"application": mine, "subjects": subjects})
}

type Form struct {
	SchoolID  int64  `json:"school_id"`
	SubjectID *int64 `json:"subject_id"`
	Note      string `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SchoolID, rule.Required, model.Exists[models.School]()),
		rule.Field(&f.SubjectID, rule.When(f.SubjectID != nil, model.Exists[models.Subject]())),
		rule.Field(&f.Note, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	approved, err := model.Query[models.TeacherApplication]().WhereEq("user_id", user.ID).WhereEq("status", models.Approved).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if approved {
		return web.Invalid("school_id", "You are already an approved teacher.")
	}
	if err := actions.ApplyToTeach(r, user.ID, form.SchoolID, form.SubjectID, form.Note); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Thank you. We will check your details and open your teacher tools.")

	return web.Back()
}
