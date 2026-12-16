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

// Store starts the sitting, or takes the student back to the one they began.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	exam, err := exams.Visible(r, user).FromRoute(r, "exam")
	if err != nil {
		return web.Fail(err)
	}

	attempt, err := actions.StartExam(r, user, &exam)
	switch {
	case err == nil:
		return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
	case errors.Is(err, actions.ErrExamClosed):
		inertia.Flash(r, "toast", "This exam is not open right now.")
	case errors.Is(err, actions.ErrExamEmpty):
		inertia.Flash(r, "toast", "This exam has no questions yet.")
	default:
		return web.Fail(err)
	}

	return web.Back()
}
