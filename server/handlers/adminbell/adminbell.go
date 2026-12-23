// Package adminbell is what opens under the bell in the admin panel: the staff member's newest messages and the work
// waiting for them. Index lists every message.
package adminbell

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/bell"
	"app/handlers/inbox"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	props, err := inbox.Page(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Inbox", props)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	data, err := bell.Messages(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if data["alerts"], err = actions.StaffAlerts(r, user, ""); err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

// Update marks every message and alert read.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := actions.ReadAlerts(r, user); err != nil {
		return web.Fail(err)
	}
	if err := actions.ReadInbox(r, user.ID); err != nil {
		return web.Fail(err)
	}

	return Show(r)
}
