// Package today starts the student's Daily Dose, which Home shows.
package today

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show keeps old links working: the Daily Dose is on Home.
func Show(_ *web.Request) *web.Response {
	return web.RedirectRoute("dashboard")
}

// Store starts or continues today's Daily Dose.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	session, err := actions.Dose(r, user, actions.Today(r))
	if errors.Is(err, actions.ErrNoDose) {
		inertia.Flash(r, "error", "There are no questions for your group yet. · তোমার বিভাগে এখনো প্রশ্ন নেই।")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if session.FinishedAt != nil && session.AttemptID != nil {
		return web.RedirectRoute("attempts.show", "attempt", *session.AttemptID)
	}
	attempt, err := actions.StartDose(r, user, session)
	if errors.Is(err, actions.ErrNoDose) {
		inertia.Flash(r, "error", "Today's questions were taken down. Try practice instead.")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}
