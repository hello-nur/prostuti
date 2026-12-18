// Package examsittings starts a student's one sitting of an exam.
package examsittings

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/exams"
	"app/models"
)

type Sitting struct {
	// TakeOver moves a one-device sitting to this browser, after the student confirmed it.
	TakeOver bool `json:"take_over"`
}

// Store starts the sitting, or takes the student back to the one they began.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	exam, err := exams.Visible(r, user).FromRoute(r, "exam")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Sitting]()
	if err != nil {
		return web.Fail(err)
	}

	attempt, err := actions.StartExam(r, user, &exam, actions.DeviceID(r), form.TakeOver)
	switch {
	case err == nil:
		return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
	case errors.Is(err, actions.ErrOtherDevice):
		inertia.Flash(r, "toast", "This exam is open on another device. Take it over here to continue; the other device stops. · পরীক্ষাটি অন্য ডিভাইসে খোলা।")
		return web.RedirectRoute("exams.show", "exam", exam.ID)
	case errors.Is(err, actions.ErrLateEntry):
		inertia.Flash(r, "toast", "The time to begin this exam has passed. · পরীক্ষায় ঢোকার সময় শেষ।")
	case errors.Is(err, actions.ErrExamClosed):
		inertia.Flash(r, "toast", "This exam is not open right now.")
	case errors.Is(err, actions.ErrExamEmpty):
		inertia.Flash(r, "toast", "This exam has no questions yet.")
	default:
		return web.Fail(err)
	}

	return web.Back()
}
