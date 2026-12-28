// Package inbox is a person's notifications (reminders, news from the team, friends, classes, answers to their reports)
// with their choices. Students, parents and teachers use the same one; staff also open it inside the admin panel.
package inbox

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/links"
	"app/models"
	"app/settings"
)

// Data is the inbox and the student's choices, for the app's API.
func Data(r *web.Request, user *models.User) (map[string]any, error) {
	messages, unread, err := actions.Inbox(r, user.ID)
	if err != nil {
		return nil, err
	}
	data, err := choices(r, user)
	if err != nil {
		return nil, err
	}
	for i, m := range messages {
		if m.URL != nil {
			messages[i].URL = new(links.AppPath(r, *m.URL))
		}
	}
	data["messages"], data["unread"] = messages, unread

	return data, nil
}

// choices are what the person wants to get, with the quiet hours.
func choices(r *web.Request, user *models.User) (map[string]any, error) {
	prefs, err := actions.PrefsOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}
	n := cfg.Notifications
	if prefs.ReminderTime == nil && n.ReminderTime != "" {
		prefs.ReminderTime = &n.ReminderTime
	}

	return map[string]any{"prefs": prefs, "quiet": map[string]string{"start": n.QuietStart, "end": n.QuietEnd}}, nil
}

type Filters struct {
	// Show is "unread", or empty for every message.
	Show string `json:"show"`
}

// Page is the props of the list itself: one page of messages, the filter and how many are unread.
func Page(r *web.Request) (inertia.Props, error) {
	filters, err := r.Query[Filters]()
	if err != nil {
		return nil, err
	}
	user := models.CurrentUser(r)
	q := model.Query[models.InboxMessage]().WhereEq("user_id", user.ID)
	if filters.Show == "unread" {
		q = q.WhereNull("read_at")
	}
	messages, err := q.OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return nil, err
	}
	unread, err := actions.UnreadInbox(r, user.ID)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"messages": messages, "unread": unread, "show": filters.Show}, nil
}

func Index(r *web.Request) *web.Response {
	props, err := Page(r)
	if err != nil {
		return web.Fail(err)
	}
	data, err := choices(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	keys, err := actions.VAPIDKeys(r)
	if err != nil {
		return web.Fail(err)
	}
	props["prefs"], props["quiet"], props["vapid_public"] = data["prefs"], data["quiet"], keys.VAPIDPublic

	return inertia.Render("Inbox", props)
}

// Show opens what a message is about and marks it read. A browser shared with someone else may still hold their old
// push messages; those lead to this person's own inbox.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	m, err := model.Query[models.InboxMessage]().WhereEq("user_id", user.ID).FromRoute(r, "message")
	if db.IsNotFound(err) {
		return web.RedirectRoute("inbox.index")
	}
	if err != nil {
		return web.Fail(err)
	}
	if m.ReadAt == nil && actions.AdminBehind(r) == nil {
		if _, err := actions.MarkMessage(r, user.ID, m.ID, true); err != nil {
			return web.Fail(err)
		}
	}
	if m.URL == nil {
		return web.RedirectRoute("inbox.index")
	}

	return web.Redirect(*m.URL)
}

// Mark says whether a message is now read.
type Mark struct {
	Read bool `json:"read"`
}

func (f *Mark) Rules() validation.Rules { return validation.For(f, rule.Field(&f.Read)) }

// Update marks a message read or unread, for the website and the app.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	m, err := model.Query[models.InboxMessage]().WhereEq("user_id", user.ID).FromRoute(r, "message")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Mark]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.MarkMessage(r, user.ID, m.ID, form.Read); err != nil {
		return web.Fail(err)
	}
	unread, err := actions.UnreadInbox(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"unread": unread})
}
