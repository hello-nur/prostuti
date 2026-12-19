// Package userreports lets a student report another student they met in a group, a challenge, a class or as a friend.
package userreports

import (
	"errors"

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
	Place  string `json:"place"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Max(300)),
		rule.Field(&f.Place, rule.When(f.Place != "", rule.In(models.UserReportPlaces...))),
	)
}

// Report notes the report, for the website and the app. A student can only report someone they have met here.
func Report(r *web.Request, user *models.User) *web.Response {
	other, err := model.Query[models.User]().WhereEq("role", models.StudentRole).FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	met, err := actions.Reportable(r, user.ID, other.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !met {
		return web.Abort(404)
	}
	if err := actions.ReportUser(r, user.ID, &other, form.Reason, form.Place); err != nil {
		if errors.Is(err, actions.ErrReportYourself) {
			return web.Invalid("user", "You cannot report yourself.")
		}
		return web.Fail(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if resp := Report(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "Thank you. Our team will look into it. · ধন্যবাদ, আমাদের টিম বিষয়টি দেখবে।")

	return web.Back()
}
