// Package sharedtutorchats shows a tutor chat a friend shared by link, and lets the reader keep a copy of their own.
package sharedtutorchats

import (
	"cmp"
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/tutorchats"
	"app/lang"
	"app/models"
)

// Show is the shared chat, read-only. Only the sharer's first name is shown, never their email or phone.
func Show(r *web.Request) *web.Response {
	chat, err := shared(r)
	if err != nil {
		return web.Fail(err)
	}
	messages, err := tutorchats.Messages(r, chat.ID, 200)
	if err != nil {
		return web.Fail(err)
	}
	owner, err := model.Find[models.User](r, chat.UserID)
	if err != nil {
		return web.Fail(err)
	}
	subject := ""
	if chat.Subject != nil {
		if s, err := model.Query[models.Subject]().WhereEq("slug", *chat.Subject).First(r); err == nil {
			subject = s.NameEn
			if lang.BanglaPage(r) {
				subject = cmp.Or(s.NameBn, subject)
			}
		}
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), &chat.Title); err != nil {
		return web.Fail(err)
	}

	type sharedMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	shown := make([]sharedMessage, len(messages))
	for i, m := range messages {
		shown[i] = sharedMessage{Role: m.Role, Content: m.Content}
	}

	return inertia.Render("Tutor/Shared", inertia.Props{
		"token":    *chat.ShareToken,
		"title":    chat.Title,
		"subject":  subject,
		"topic":    chat.Topic,
		"sharedBy": firstName(owner.Name),
		"sharedAt": chat.SharedAt,
		"mine":     chat.UserID == models.CurrentUser(r).ID,
		"messages": shown,
	})
}

// Store saves a copy of the shared chat to the reader's own chats, so they can keep asking the tutor from there.
func Store(r *web.Request) *web.Response {
	chat, err := shared(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if chat.UserID == user.ID {
		return web.Redirect("/tutor?chat=" + chat.UUID)
	}
	owner, err := model.Find[models.User](r, chat.UserID)
	if err != nil {
		return web.Fail(err)
	}

	copied := models.NewTutorChat(user.ID)
	copied.Subject, copied.Topic = chat.Subject, chat.Topic
	copied.Title = trimTitle(chat.Title + " (from " + firstName(owner.Name) + ")")
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &copied); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `insert into tutor_messages (user_id, chat_id, role, content, created_at, updated_at)
			select ?, ?, role, content, created_at, created_at from tutor_messages where chat_id = ? order by id`,
			user.ID, copied.ID, chat.ID)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Saved to your chats. Ask the tutor anything about it.")
	return web.Redirect("/tutor?chat=" + copied.UUID)
}

// shared finds a chat by its share link, or a 404 once sharing stopped.
func shared(r *web.Request) (models.TutorChat, error) {
	token := r.PathValue("token")
	if token == "" {
		return models.TutorChat{}, &db.NotFoundError{}
	}

	return model.Query[models.TutorChat]().WhereEq("share_token", token).First(r)
}

func firstName(name string) string {
	if fields := strings.Fields(name); len(fields) > 0 {
		return fields[0]
	}

	return "A friend"
}

func trimTitle(title string) string {
	if runes := []rune(title); len(runes) > 120 {
		return string(runes[:119]) + "…"
	}

	return title
}
