// Package examplans is a student's day-by-day plan up to their exam.
package examplans

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !actions.HasExamPlan(r, cfg, user) {
		return web.RedirectRoute("plus.show")
	}
	plan, err := actions.ExamPlanOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Plus/ExamPlan", inertia.Props{"plan": plan})
}

// Form without a date goes back to the group's exam routine.
type Form struct {
	ExamOn string `json:"exam_on"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ExamOn, rule.When(f.ExamOn != "", rule.DateFormat(time.DateOnly))))
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !actions.HasExamPlan(r, cfg, user) {
		return web.RedirectRoute("plus.show")
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	var day *time.Time
	if form.ExamOn != "" {
		at, err := time.Parse(time.DateOnly, form.ExamOn)
		if err != nil {
			return web.Fail(err)
		}
		if today := actions.Today(r); !at.After(today) || at.After(today.AddDate(3, 0, 0)) {
			return web.Invalid("exam_on", "Choose a day after today, within three years.")
		}
		day = &at
	}
	if err := actions.SetExamDay(r, user, day); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Your plan is ready.")

	return web.Back()
}
