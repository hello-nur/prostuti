// Package notificationprefs saves which messages a student gets, when the daily reminder comes, and how.
package notificationprefs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	ReminderTime *string `json:"reminder_time"`
	Reminders    bool    `json:"reminders"`
	News         bool    `json:"news"`
	Social       bool    `json:"social"`
	Classes      bool    `json:"classes"`
	Push         bool    `json:"push"`
	Email        bool    `json:"email"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReminderTime, rule.When(f.ReminderTime != nil && *f.ReminderTime != "", rule.DateFormat("15:04"))),
		rule.Field(&f.Reminders), rule.Field(&f.News), rule.Field(&f.Social), rule.Field(&f.Classes),
		rule.Field(&f.Push), rule.Field(&f.Email),
	)
}

// Save validates and stores the choices, for the website and the app.
func Save(r *web.Request, user *models.User) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	p := models.NotificationPrefs{ReminderTime: form.ReminderTime, Reminders: form.Reminders, News: form.News,
		Social: form.Social, Classes: form.Classes, Push: form.Push, Email: form.Email}
	if p.ReminderTime != nil && *p.ReminderTime == "" {
		p.ReminderTime = nil
		p.Reminders = false
	}
	if err := actions.SavePrefs(r, user.ID, p); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	if resp := Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}
