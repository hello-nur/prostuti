// Package chattyping tells the other person in a private chat that someone is writing.
package chattyping

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/chats"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	chat, resp := chats.Mine(r)
	if resp != nil {
		return resp
	}
	if err := actions.ChatTyping(r, models.CurrentUser(r).ID, &chat); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
