// Package chatmessages sends, changes and deletes messages in a private chat.
package chatmessages

import (
	"encoding/base64"
	"os"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/chats"
	"app/lang"
	"app/models"
	"app/settings"
)

type Form struct {
	Body  string      `json:"body"`
	Ready *int        `json:"ready"`
	File  *web.Upload `json:"file"`
	// The app sends the file's name and its data: URL or base64 instead.
	Name string `json:"name"`
	Data string `json:"data"`
	// The app also sends the language it is in, and told when its chat page says that admins can read the chat.
	Lang string `json:"lang"`
	Told bool   `json:"told"`
}

// input reads the file, if any, from the upload or from the app's text.
func (f *Form) input() (actions.ChatInput, error) {
	in := actions.ChatInput{Body: f.Body, Ready: f.Ready}
	switch {
	case f.File != nil:
		data, err := os.ReadFile(f.File.Path())
		if err != nil {
			return in, err
		}
		in.File = &actions.ChatUpload{Name: f.File.Name, Data: data}
	case f.Data != "":
		text := f.Data
		if _, rest, ok := strings.Cut(text, ";base64,"); ok {
			text = rest
		}
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			return in, actions.ErrChatFileType
		}
		in.File = &actions.ChatUpload{Name: f.Name, Data: data}
	}

	return in, nil
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Max(1000)), rule.Field(&f.Name, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	chat, resp := chats.Mine(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	in, err := form.input()
	if err != nil {
		return chats.Refuse(err)
	}
	in.Language, in.Told = lang.Of(r), form.Told || !chats.IsApp(r)
	if slices.Contains(lang.Languages, form.Lang) {
		in.Language = form.Lang
	}
	message, err := actions.SendChat(r, models.CurrentUser(r), &chat, in)
	if err != nil {
		return chats.Refuse(err)
	}
	if chats.IsApp(r) {
		return web.JSON(map[string]any{"id": message.ID, "worry": message.Worry}).WithStatus(201)
	}

	return web.Back()
}

type Edit struct {
	Body string `json:"body"`
}

func (f *Edit) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Max(1000)))
}

// Update changes the person's own message until the other person has seen it.
func Update(r *web.Request) *web.Response {
	chat, resp := chats.Mine(r)
	if resp != nil {
		return resp
	}
	message, err := mine(r, &chat)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Edit]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.EditChat(r, models.CurrentUser(r), &chat, &message, form.Body); err != nil {
		return chats.Refuse(err)
	}

	return chats.Done(r)
}

// mine finds the message in the address, when the person wrote it and did not delete it.
func mine(r *web.Request, chat *models.Chat) (models.ChatMessage, error) {
	return model.Query[models.ChatMessage]().WhereEq("chat_id", chat.ID).WhereEq("user_id", models.CurrentUser(r).ID).
		WhereNull("deleted_at").FromRoute(r, "message")
}

// Destroy deletes the person's own message. Staff can still read it if the chat is reported.
func Destroy(r *web.Request) *web.Response {
	chat, resp := chats.Mine(r)
	if resp != nil {
		return resp
	}
	message, err := mine(r, &chat)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &message, db.Values{"deleted_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return chats.Done(r)
}

// Limits lets through the largest file an admin can allow, also as the app's base64.
var Limits = web.Limits{Uploads: (settings.ChatMaxMB + 1) << 20, Body: (settings.ChatMaxMB + 1) << 20 * 4 / 3}
