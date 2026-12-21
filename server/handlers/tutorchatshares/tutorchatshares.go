// Package tutorchatshares turns a tutor chat's share link on and off.
package tutorchatshares

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/handlers/tutorchats"
)

// Store makes a share link for the chat, or keeps the one it already has.
func Store(r *web.Request) *web.Response {
	chat, err := tutorchats.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	if chat.ShareToken == nil {
		_, err := db.Table("tutor_chats").WhereEq("id", chat.ID).Update(r, db.Values{"share_token": str.UUID(), "shared_at": date.Now(r)})
		if err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Share link ready. Anyone you send it to can read this chat.")
	return web.Back()
}

// Destroy stops sharing: the old link stops working, and sharing again makes a new one.
func Destroy(r *web.Request) *web.Response {
	chat, err := tutorchats.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("tutor_chats").WhereEq("id", chat.ID).Update(r, db.Values{"share_token": nil, "shared_at": nil}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sharing stopped. The old link no longer works.")
	return web.Back()
}
