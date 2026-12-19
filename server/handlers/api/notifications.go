package api

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/inbox"
	"app/handlers/notificationprefs"
	"app/models"
	"app/push"
	"app/settings"
)

// Inbox is the student's messages, unread count and notification choices. It does not mark them read: the app
// calls InboxRead once it shows them.
func Inbox(r *web.Request) *web.Response {
	data, err := inbox.Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

func InboxRead(r *web.Request) *web.Response {
	if err := actions.ReadInbox(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func NotificationPrefs(r *web.Request) *web.Response {
	if resp := notificationprefs.Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

// PushConfig is the public Firebase settings the app needs to ask for a push token; empty until an admin sets them.
func PushConfig(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	n := cfg.Notifications
	project := ""
	if n.FirebaseAccount != "" {
		if a, err := pushAccount(n.FirebaseAccount); err == nil {
			project = a
		}
	}

	return web.JSON(map[string]any{
		"enabled":    project != "" && n.FirebaseAppID != "" && n.FirebaseAPIKey != "",
		"project_id": project, "app_id": n.FirebaseAppID, "api_key": n.FirebaseAPIKey, "sender_id": n.FirebaseSenderID,
	})
}

func pushAccount(raw string) (string, error) {
	a, err := push.ParseAccount(raw)

	return a.ProjectID, err
}
