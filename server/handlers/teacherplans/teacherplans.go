// Package teacherplans shows a teacher what Teacher Pro adds and takes the details of a payment.
package teacherplans

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/plans"
	"app/models"
	"app/settings"
)

// mine is the signed-in teacher when the plan is for them. Admins who also teach have all of it without paying.
func mine(r *web.Request) (*models.User, *web.Response) {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	plan, err := actions.PlanOf(r, user)
	if err != nil {
		return nil, web.Fail(err)
	}
	if plan != settings.TeacherPlan || !cfg.Plans.Teacher.On {
		return nil, web.RedirectRoute("teacher.home")
	}

	return user, nil
}

func Show(r *web.Request) *web.Response {
	user, resp := mine(r)
	if resp != nil {
		return resp
	}
	view, err := plans.ViewOf(r, settings.TeacherPlan, user, user, "/teacher/plan/payments")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Plan", inertia.Props{"view": view})
}

func Store(r *web.Request) *web.Response {
	user, resp := mine(r)
	if resp != nil {
		return resp
	}

	return plans.Pay(r, settings.TeacherPlan, user, user)
}
