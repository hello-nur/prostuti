package submissions

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	attempt, err := model.FromRoute[models.Attempt](r, "attempt")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewAttempt(&attempt)); err != nil {
		return web.Fail(err)
	}

	if err := actions.CheckDevice(&attempt, actions.DeviceID(r)); err != nil {
		return web.RedirectRoute("exams.show", "exam", *attempt.ExamID)
	}
	if err := actions.Submit(r, &attempt); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}
