// Package friendrequests takes back a friend request the student sent.
package friendrequests

import (
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

// Cancel takes back the request to the student in the address, for the website and the app. It reports false when none
// was waiting.
func Cancel(r *web.Request, user *models.User) (bool, error) {
	student, err := r.PathInt("student")
	if err != nil {
		return false, err
	}

	return actions.CancelRequest(r, user.ID, int64(student))
}

func Destroy(r *web.Request) *web.Response {
	cancelled, err := Cancel(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if cancelled {
		lang.Flash(r, "toast", "Friend request cancelled.")
	} else {
		lang.Flash(r, "toast", "This request was already answered.")
	}

	return web.Back()
}
