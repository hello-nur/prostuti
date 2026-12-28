// Package chats is a person's private chats, on the student site, in the teacher and admin panels, and in the app.
package chats

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// Elsewhere refuses staff outside their own panel, where the panel's two-factor check would not hold.
func Elsewhere(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !user.IsStaff() || strings.HasPrefix(r.URL.Path, "/admin/") || strings.HasPrefix(r.URL.Path, "/teacher/") {
		return nil
	}
	if r.Method == http.MethodGet && !IsApp(r) {
		return web.Redirect(actions.ChatHome(r, user))
	}

	return web.Abort(http.StatusForbidden)
}

// Mine finds a chat the person is in.
func Mine(r *web.Request) (models.Chat, *web.Response) {
	if resp := Elsewhere(r); resp != nil {
		return models.Chat{}, resp
	}
	id := models.CurrentUser(r).ID
	chat, err := model.Query[models.Chat]().WhereRaw("(low_id = ? or high_id = ?)", id, id).FromRoute(r, "chat")
	if err != nil {
		return chat, web.Fail(err)
	}

	return chat, nil
}

// Refuse turns a chat rule someone ran into into a message, and any other error into a failure.
func Refuse(err error) *web.Response {
	var rule actions.ChatRule
	if errors.As(err, &rule) {
		return web.Invalid("chat", rule.Error())
	}

	return web.Fail(err)
}

// IsApp tells whether the Android app asked, which gets JSON instead of a page.
func IsApp(r *web.Request) bool { return strings.HasPrefix(r.URL.Path, "/api/") }

// Done answers a change that went well.
func Done(r *web.Request) *web.Response {
	if IsApp(r) {
		return web.NoContent()
	}

	return web.Back()
}

type Search struct {
	Text  string `json:"q"`
	Shown int    `json:"shown"`
}

func Index(r *web.Request) *web.Response { return page(r, nil) }

func Show(r *web.Request) *web.Response {
	chat, resp := Mine(r)
	if resp != nil {
		return resp
	}

	return page(r, &chat)
}

// page is the list of chats with one of them open, if any. The list comes last, so that the open chat counts as read.
func page(r *web.Request, chat *models.Chat) *web.Response {
	if resp := Elsewhere(r); resp != nil {
		return resp
	}
	user := models.CurrentUser(r)
	query, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	data := map[string]any{"chat": nil}
	if chat != nil {
		if data["chat"], err = actions.ViewChat(r, user, chat, query.Shown); err != nil {
			return web.Fail(err)
		}
	}
	if data["chats"], err = actions.ChatsOf(r, user); err != nil {
		return web.Fail(err)
	}
	if chat == nil {
		text := []rune(query.Text)
		if data["contacts"], err = actions.ChatContacts(r, user, string(text[:min(len(text), 100)])); err != nil {
			return web.Fail(err)
		}
		data["search"] = query.Text
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	data["team_reads"] = cfg.Chats.ReadAll
	if data["privacy"], err = actions.ChatPrivacyOf(r, user); err != nil {
		return web.Fail(err)
	}
	if IsApp(r) {
		if view, ok := data["chat"].(actions.ChatView); ok {
			if err := link(r, user.ID, view.Messages); err != nil {
				return web.Fail(err)
			}
		}
		return web.JSON(data)
	}
	data["base"] = actions.ChatHome(r, user)
	if data["finds_students"], err = actions.WritesToStudents(r, cfg.Chats, user); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Chats", inertia.Props(data))
}

type Form struct {
	UserID int64 `json:"user_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required))
}

// Store opens the chat with someone.
func Store(r *web.Request) *web.Response {
	if resp := Elsewhere(r); resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	chat, err := actions.OpenChat(r, user, form.UserID)
	if err != nil {
		return Refuse(err)
	}
	if IsApp(r) {
		return web.JSON(map[string]any{"id": chat.ID}).WithStatus(201)
	}

	return web.Redirect(fmt.Sprintf("%s/%d", actions.ChatHome(r, user), chat.ID))
}

// Change mutes a chat or stops its messages, or takes that back.
type Change struct {
	Muted   *bool `json:"muted"`
	Stopped *bool `json:"stopped"`
}

func (f *Change) Rules() validation.Rules { return validation.For(f) }

func Update(r *web.Request) *web.Response {
	chat, resp := Mine(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetChat(r, models.CurrentUser(r).ID, &chat, form.Muted, form.Stopped); err != nil {
		return web.Fail(err)
	}

	return Done(r)
}

// link puts on each file a link that works without signing in, for a few hours at most. The link stays the same within
// the hour, so that the app does not load a photo again each time it looks for messages.
func link(r *web.Request, userID int64, messages []actions.ChatMessageView) error {
	until := date.Now(r).Truncate(time.Hour).Add(2 * time.Hour)
	for _, m := range messages {
		if m.File == nil || m.File.Gone {
			continue
		}
		ends := until
		if m.File.ExpiresAt.Before(ends) {
			ends = m.File.ExpiresAt
		}
		link, err := urls.TemporarySignedRouteUntil(r, "api.chat-files.show", ends, "message", m.ID, "user", userID)
		if err != nil {
			return err
		}
		m.File.URL = link
	}

	return nil
}
