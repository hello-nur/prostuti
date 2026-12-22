// Package adminnotifications sets quiet hours, the daily reminder's wording, and the Firebase keys for the app.
package adminnotifications

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/push"
	"app/settings"
)

func Edit(r *web.Request) *web.Response {
	n, err := actions.VAPIDKeys(r)
	if err != nil {
		return web.Fail(err)
	}
	project := ""
	if a, err := push.ParseAccount(n.FirebaseAccount); err == nil {
		project = a.ProjectID
	}
	n.FirebaseAccount, n.VAPIDPrivate = "", ""

	return inertia.Render("Admin/Notifications", inertia.Props{
		"notifications": n, "firebase_project": project, "defaults": settings.DefaultNotifications(),
	})
}

type Form struct {
	QuietStart       string             `json:"quiet_start"`
	QuietEnd         string             `json:"quiet_end"`
	ReminderTime     string             `json:"reminder_time"`
	StopAfterDays    int                `json:"stop_after_days"`
	CircularDays     int                `json:"circular_days"`
	ExamDays         *int               `json:"exam_days"`
	Reminders        []settings.Wording `json:"reminders"`
	FirebaseAccount  string             `json:"firebase_account"`
	ClearFirebase    bool               `json:"clear_firebase"`
	FirebaseAppID    string             `json:"firebase_app_id"`
	FirebaseAPIKey   string             `json:"firebase_api_key"`
	FirebaseSenderID string             `json:"firebase_sender_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QuietStart, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.QuietEnd, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.ReminderTime, rule.When(f.ReminderTime != "", rule.DateFormat("15:04"))),
		rule.Field(&f.StopAfterDays, rule.Between(1, 365)),
		rule.Field(&f.CircularDays, rule.Between(0, 30)),
		rule.Field(&f.ExamDays, rule.Between(0, 30)),
		rule.Field(&f.Reminders, rule.Required, rule.Max(30)),
		rule.Field(&f.FirebaseAccount, rule.Max(10000)),
		rule.Field(&f.ClearFirebase),
		rule.Field(&f.FirebaseAppID, rule.Max(200)),
		rule.Field(&f.FirebaseAPIKey, rule.Max(200)),
		rule.Field(&f.FirebaseSenderID, rule.Max(50)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	for _, w := range form.Reminders {
		if strings.TrimSpace(w.En) == "" || strings.TrimSpace(w.Bn) == "" || len(w.En) > 160 || len(w.Bn) > 400 {
			return web.Invalid("reminders", "Every reminder needs a short English and Bangla wording.")
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Notifications
	next := old
	next.QuietStart, next.QuietEnd, next.ReminderTime = form.QuietStart, form.QuietEnd, form.ReminderTime
	next.StopAfterDays, next.Reminders, next.CircularDays = form.StopAfterDays, form.Reminders, form.CircularDays
	if form.ExamDays != nil {
		next.ExamDays = *form.ExamDays
	}
	next.FirebaseAppID = strings.TrimSpace(form.FirebaseAppID)
	next.FirebaseAPIKey = strings.TrimSpace(form.FirebaseAPIKey)
	next.FirebaseSenderID = strings.TrimSpace(form.FirebaseSenderID)
	switch {
	case form.ClearFirebase:
		next.FirebaseAccount = ""
	case strings.TrimSpace(form.FirebaseAccount) != "":
		if _, err := push.ParseAccount(form.FirebaseAccount); err != nil {
			return web.Invalid("firebase_account", "This is not a working Firebase service account file: "+err.Error())
		}
		next.FirebaseAccount = strings.TrimSpace(form.FirebaseAccount)
	}
	cfg.Notifications = next
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	// The audit names what changed, never the service account itself.
	changes := map[string]any{
		"quiet":         []string{old.QuietStart + "–" + old.QuietEnd, next.QuietStart + "–" + next.QuietEnd},
		"reminder_time": []string{old.ReminderTime, next.ReminderTime}, "reminders": len(next.Reminders),
		"firebase_account_changed": old.FirebaseAccount != next.FirebaseAccount,
	}
	if err := actions.Audit(r, "settings.notifications_updated", "settings", 0, changes); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Notification settings saved.")

	return web.Back()
}
