// Package adminchatrules sets who can write to whom in private chats.
package adminchatrules

import (
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[struct {
		Text string `json:"q"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	people, err := actions.ChosenChatPeople(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	found, err := actions.FindChatPeople(r, query.Text)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/ChatSettings", inertia.Props{
		"rules": cfg.Chats, "people": people.WithQueryString(), "found": found, "search": query.Text,
	})
}

type Form struct {
	settings.Chats `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReadyFriends, rule.Required, rule.Max(30)),
		rule.Field(&f.ReadyStudent, rule.Required, rule.Max(30)),
		rule.Field(&f.ReadyTeacher, rule.Required, rule.Max(30)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	for field, list := range map[string][]settings.ReadyMessage{
		"ready_friends": form.ReadyFriends, "ready_student": form.ReadyStudent, "ready_teacher": form.ReadyTeacher,
	} {
		for _, m := range list {
			if strings.TrimSpace(m.En) == "" || strings.TrimSpace(m.Bn) == "" || len([]rune(m.En)) > 200 || len([]rune(m.Bn)) > 200 {
				return web.Invalid(field, "Every ready-made message needs English and Bangla, up to 200 letters each.")
			}
		}
	}
	for field, p := range map[string]settings.ChatPlan{"free": form.Free, "premium": form.Premium, "team": form.Team, "admin": form.Admin} {
		if p.PerDay < 1 || p.PerDay > 5000 || p.FilesPerDay < 1 || p.FilesPerDay > 500 || p.FileMB < 1 || p.FileMB > settings.ChatMaxMB ||
			p.FileHours < 1 || p.FileHours > 720 || p.MessageDays < 0 || p.MessageDays > 3650 {
			return web.Invalid(field, fmt.Sprintf("Allowed: 1 to 5000 messages and 1 to 500 files a day, files of 1 to %d MB kept 1 to 720 hours, and messages kept up to 3650 days (0 keeps them).", settings.ChatMaxMB))
		}
	}
	if form.KeepDays < 1 || form.KeepDays > settings.ChatKeepDays {
		return web.Invalid("keep_days", fmt.Sprintf("Reported messages and files can wait 1 to %d days.", settings.ChatKeepDays))
	}
	for field, kinds := range map[string][]string{"types_students": form.TypesStudents, "types_staff": form.TypesStaff} {
		for _, kind := range kinds {
			if !slices.Contains(settings.ChatFileKinds, kind) {
				return web.Invalid(field, "Choose photos, PDF, Office or text files.")
			}
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Chats
	cfg.Chats = form.Chats
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.chats_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Chats}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Chat rules saved.")

	return web.Back()
}
