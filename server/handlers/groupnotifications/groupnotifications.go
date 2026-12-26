// Package groupnotifications turns a study group's notifications on or off for one member.
package groupnotifications

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/handlers/studygroups"
	"app/models"
)

type Form struct {
	Muted bool `json:"muted"`
}

func Update(r *web.Request) *web.Response {
	group, resp := studygroups.Mine(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", models.CurrentUser(r).ID).
		Update(r, db.Values{"muted": form.Muted})
	if err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "Saved. · সংরক্ষণ হয়েছে।")
}
