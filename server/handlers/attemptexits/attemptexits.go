// Package attemptexits counts the times a student leaves the exam screen, which exam managers see beside the results.
package attemptexits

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
	if err := actions.RecordExit(r, &attempt); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
