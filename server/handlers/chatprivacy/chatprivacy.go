// Package chatprivacy lets someone choose what the people they chat with see, and who may write to them.
package chatprivacy

import (
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/handlers/chats"
	"app/models"
)

type Form struct {
	Presence validation.Sometimes[bool] `json:"presence"`
	Receipts validation.Sometimes[bool] `json:"receipts"`
	Writes   validation.Sometimes[bool] `json:"writes"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("users").WhereEq("id", models.CurrentUser(r).ID).Update(r, db.Values{
		"chat_presence": form.Presence, "chat_receipts": form.Receipts, "chat_writes": form.Writes,
	}); err != nil {
		return web.Fail(err)
	}

	return chats.Done(r)
}
