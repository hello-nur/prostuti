// Package groupclosures closes a study group for everyone.
package groupclosures

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/studygroups"
	"app/lang"
)

// Store closes the group the student leads.
func Store(r *web.Request) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	if err := model.Delete(r, &group); err != nil {
		return web.Fail(err)
	}
	if studygroups.IsApp(r) {
		return web.NoContent()
	}
	lang.Flash(r, "toast", "The group is closed. · গ্রুপটি বন্ধ হয়েছে।")

	return web.RedirectRoute("friends.index")
}
