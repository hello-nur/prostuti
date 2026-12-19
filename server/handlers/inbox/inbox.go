// Package inbox is a student's messages (reminders, news from the team, friends and classes) with their notification
// choices. Opening it marks the messages read.
package inbox

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// Data is the inbox and the student's choices, shared with the app's API.
func Data(r *web.Request, user *models.User) (map[string]any, error) {
	messages, unread, err := actions.Inbox(r, user.ID)
	if err != nil {
		return nil, err
	}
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

	return map[string]any{
		"messages": messages, "unread": unread, "prefs": prefs,
		"quiet": map[string]string{"start": n.QuietStart, "end": n.QuietEnd},
	}, nil
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	data, err := Data(r, user)
	if err != nil {
		return web.Fail(err)
	}
	keys, err := actions.VAPIDKeys(r)
	if err != nil {
		return web.Fail(err)
	}
	data["vapid_public"] = keys.VAPIDPublic
	if err := actions.ReadInbox(r, user.ID); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Inbox", inertia.Props(data))
}
