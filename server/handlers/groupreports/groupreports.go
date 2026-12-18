// Package groupreports lets a member report a study group to staff, for its name or what happens in it.
package groupreports

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(300)))
}

// Report notes the report, for the website and the app.
func Report(r *web.Request, user *models.User) *web.Response {
	group, err := model.Query[models.StudyGroup]().
		WhereIn("id", db.Table("study_group_members").WhereEq("user_id", user.ID).Select("study_group_id")).FromRoute(r, "group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReportGroup(r, user.ID, &group, form.Reason); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if resp := Report(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "Thank you. Our team will look at this group.")

	return web.Back()
}
