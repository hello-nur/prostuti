// Package tutorchatsends sends a tutor chat to the student's Prostuti friends: each one gets an inbox message and a
// phone notification that opens the chat.
package tutorchatsends

import (
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/tutorchats"
	"app/models"
)

type Send struct {
	FriendIDs []int64 `json:"friend_ids"`
}

func (f *Send) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.FriendIDs, rule.Required, rule.Max(50)))
}

func Store(r *web.Request) *web.Response {
	chat, err := tutorchats.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Send]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	// Only accepted friends can be sent a chat, whatever ids the form holds.
	friends, _, err := actions.FriendsOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	var to []int64
	for _, f := range friends {
		if slices.Contains(form.FriendIDs, f.UserID) {
			to = append(to, f.UserID)
		}
	}
	if len(to) == 0 {
		return web.Invalid("friend_ids", "Pick at least one of your Prostuti friends.")
	}

	// Friends open the chat through its share link, so sending a chat shares it.
	token := ""
	if chat.ShareToken != nil {
		token = *chat.ShareToken
	} else {
		token = str.UUID()
		if _, err := db.Table("tutor_chats").WhereEq("id", chat.ID).Update(r, db.Values{"share_token": token, "shared_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	err = actions.Notify(r, to, actions.Note{
		Kind:    models.NoteSocial,
		TitleEn: user.Name + " shared a tutor chat", TitleBn: user.Name + " একটি টিউটর চ্যাট শেয়ার করেছে",
		BodyEn: "“" + chat.Title + "” — read it and save a copy to ask your own questions.",
		BodyBn: "“" + chat.Title + "” — পড়ো, আর নিজের প্রশ্ন করতে একটি কপি রেখে দাও।",
		URL:    "/tutor/shared/" + token,
		Dedupe: fmt.Sprintf("tutor-share:%d", chat.ID),
	})
	if err != nil {
		return web.Fail(err)
	}

	sent := "1 friend"
	if len(to) > 1 {
		sent = fmt.Sprintf("%d friends", len(to))
	}
	inertia.Flash(r, "toast", "Sent to "+sent+". They’ll find it in their inbox.")
	return web.Back()
}
