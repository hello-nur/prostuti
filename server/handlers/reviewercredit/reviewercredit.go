// Package reviewercredit lets a reviewer choose whether students see "Checked by <name>" on questions they approved.
package reviewercredit

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Credit struct {
	Show bool `json:"show"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Credit]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	if err := model.Update(r, user, db.Values{"reviewer_credit": form.Show}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "reviewer.credit_changed", "user", user.ID, map[string]any{"show": form.Show}); err != nil {
		return web.Fail(err)
	}

	if form.Show {
		inertia.Flash(r, "toast", "Students now see your name on questions you approved.")
	} else {
		inertia.Flash(r, "toast", "Your name is hidden from students.")
	}

	return web.Back()
}
