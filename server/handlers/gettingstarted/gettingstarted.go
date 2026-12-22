// Package gettingstarted lets a new student close the checklist on Home.
package gettingstarted

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentUser(r).Student, db.Values{"guide_closed_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
