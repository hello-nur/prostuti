// Package accountdeletions lets students delete their account, with an undo period before it goes.
package accountdeletions

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	on, err := actions.RequestDeletion(r, user)
	if errors.Is(err, actions.ErrStaffCannotDelete) {
		return web.Abort(403)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "account.deletion_requested", "user", user.ID, map[string]any{"deletes_on": on}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Your account will be deleted on "+on.In(actions.Dhaka).Format("2 January")+". You can undo it until then.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.DeleteRequestedAt == nil {
		return web.Back()
	}
	if err := actions.CancelDeletion(r, user); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "account.deletion_cancelled", "user", user.ID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Your account is kept.")

	return web.Back()
}
