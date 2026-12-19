// Package profileschools sets the school a student picked from the list.
package profileschools

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	SchoolID *int64 `json:"school_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SchoolID, rule.When(f.SchoolID != nil, model.Exists[models.School]())))
}

// Save stores the student's school, or clears it, for the website and the app.
func Save(r *web.Request, user *models.User) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("students").WhereEq("user_id", user.ID).Update(r, db.Values{"school_id": form.SchoolID}); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	if resp := Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "School saved.")

	return web.Back()
}
