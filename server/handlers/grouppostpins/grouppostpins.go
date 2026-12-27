// Package grouppostpins keeps one post at the top of a study group.
package grouppostpins

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/groupposts"
	"app/handlers/studygroups"
	"app/models"
)

type Form struct {
	Pinned bool `json:"pinned"`
}

func Update(r *web.Request) *web.Response {
	group, post, resp := groupposts.Find(r)
	if resp != nil {
		return resp
	}
	runs, err := actions.RunsGroup(r, &group, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if !runs {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.PinPost(r, &group, &post, form.Pinned); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "")
}
