// Package groupmoderators lets a leader choose who helps run the group.
package groupmoderators

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
)

// Store makes a member a moderator.
func Store(r *web.Request) *web.Response { return set(r, true) }

// Destroy makes a moderator an ordinary member again.
func Destroy(r *web.Request) *web.Response { return set(r, false) }

func set(r *web.Request, on bool) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	member, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetModerator(r, &group, int64(member), on); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "Saved. · সংরক্ষণ হয়েছে।")
}
