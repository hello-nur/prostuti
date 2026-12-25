// Package friendsettings lets a student choose who can find them: friends who have their number, and other students in
// the list.
package friendsettings

import (
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type Form struct {
	Findable validation.Sometimes[bool] `json:"findable"`
	Listed   validation.Sometimes[bool] `json:"listed"`
}

// Save stores the choice, for the website and the app.
func Save(r *web.Request, user *models.User) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("students").WhereEq("user_id", user.ID).Update(r, db.Values{"findable": form.Findable, "listed": form.Listed}); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	if resp := Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	lang.Flash(r, "toast", "Saved.")

	return web.Back()
}
