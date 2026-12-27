// Package childplans lets a parent pay for the Plus of a child they follow.
package childplans

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/plans"
	"app/models"
	"app/settings"
)

// child is one of the signed-in parent's children whom Plus is for.
func child(r *web.Request) (*models.GuardianLink, *web.Response) {
	link, err := model.Query[models.GuardianLink]().With("student.student").WhereEq("guardian_id", models.CurrentUser(r).ID).FromRoute(r, "link")
	if err != nil {
		return nil, web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	plan, err := actions.PlanOf(r, link.Student)
	if err != nil {
		return nil, web.Fail(err)
	}
	if plan != settings.StudentPlan || !cfg.Plans.Student.On {
		return nil, web.RedirectRoute("parent.index")
	}

	return &link, nil
}

func Show(r *web.Request) *web.Response {
	link, resp := child(r)
	if resp != nil {
		return resp
	}
	view, err := plans.ViewOf(r, settings.StudentPlan, link.Student, models.CurrentUser(r), "/parent/children/"+r.PathValue("link")+"/plus")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Parent/Plus", inertia.Props{"view": view, "child": link.Student.Name})
}

func Store(r *web.Request) *web.Response {
	link, resp := child(r)
	if resp != nil {
		return resp
	}

	return plans.Pay(r, settings.StudentPlan, link.Student, models.CurrentUser(r))
}
