// Package groupcodes gives a study group a new invite code, so the old one stops working.
package groupcodes

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
)

func Store(r *web.Request) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	if err := model.Update(r, &group, db.Values{"invite_code": actions.NewCode(7)}); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "The group has a new code. The old one no longer works. · গ্রুপের নতুন কোড হয়েছে। পুরোনোটি আর কাজ করবে না।")
}
