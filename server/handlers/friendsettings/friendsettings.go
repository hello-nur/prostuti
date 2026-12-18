// Package friendsettings lets a student agree, or stop agreeing, to be found by friends who have their number.
package friendsettings

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Findable bool `json:"findable"`
}

// Save stores the choice, for the website and the app.
func Save(r *web.Request, user *models.User) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("students").WhereEq("user_id", user.ID).Update(r, db.Values{"findable": form.Findable}); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	if resp := Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}
