// Package adminchatchecks is where staff check reported and worrying chat messages, and find the chats they may
// read.
package adminchatchecks

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

func Index(r *web.Request) *web.Response {
	query, err := r.Query[struct {
		Text string `json:"q"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	checks, err := actions.ChatChecks(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	chats, err := actions.OpenChats(r, query.Text, r.PageNamed("chats", 20))
	if err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/ChatChecks", inertia.Props{
		"checks": checks.WithQueryString(), "chats": chats.WithQueryString(), "search": query.Text, "read_all": cfg.Chats.ReadAll,
	})
}

// Decision keeps the message, deletes it, or deletes it and warns its writer.
type Decision struct {
	Action string `json:"action"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Action, rule.Required, rule.In("restore", "delete", "warn")))
}

func Update(r *web.Request) *web.Response {
	message, err := model.FromRoute[models.ChatMessage](r, "message")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	// Only a reported or worrying message is theirs to decide on; the rest of the chats are private.
	reported, err := db.Table("chat_message_reports").WhereEq("chat_message_id", message.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !reported && !message.Worry {
		return web.Abort(404)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		decide := actions.RemoveChat
		if form.Action == "restore" {
			decide = actions.RestoreChat
		}
		if err := decide(ctx, &message); err != nil {
			return err
		}
		if form.Action == "warn" {
			if err := actions.WarnChat(ctx, message.UserID); err != nil {
				return err
			}
		}
		return actions.AuditIn(ctx, r, "chat_message."+form.Action, "chat_message", message.ID, map[string]any{"user_id": message.UserID, "chat_id": message.ChatID})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{
		"restore": "Checked. The message stays.", "delete": "Message deleted.", "warn": "Message deleted and its writer warned.",
	}[form.Action])

	return web.Back()
}
