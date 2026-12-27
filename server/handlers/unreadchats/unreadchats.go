// Package unreadchats keeps the number on the floating chat button up to date.
package unreadchats

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	n, err := actions.UnreadChats(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"unread": n})
}
