// Package adminchatpeople lets staff decide for one person whether they send photos and files in chats, and how much.
package adminchatpeople

import (
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// Form holds the decision. A limit left out follows the person's plan.
type Form struct {
	Files       bool `json:"files"`
	FilesPerDay *int `json:"files_per_day"`
	FileMB      *int `json:"file_mb"`
	FileHours   *int `json:"file_hours"`
}

func Update(r *web.Request) *web.Response {
	person, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	for _, limit := range []struct {
		value *int
		most  int
	}{{form.FilesPerDay, 500}, {form.FileMB, settings.ChatMaxMB}, {form.FileHours, 720}} {
		if limit.value != nil && (*limit.value < 1 || *limit.value > limit.most) {
			return web.Invalid("person", fmt.Sprintf("Allowed: 1 to 500 files a day, of 1 to %d MB, kept 1 to 720 hours. Leave a box empty to follow their plan.", settings.ChatMaxMB))
		}
	}
	err = actions.AllowChatFiles(r, &person, models.ChatAllowance{
		Files: form.Files, FilesPerDay: form.FilesPerDay, FileMB: form.FileMB, FileHours: form.FileHours, SetBy: &models.CurrentUser(r).ID,
	})
	if rule, ok := errors.AsType[actions.ChatRule](err); ok {
		return web.Invalid("person", rule.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "chat_person.updated", "user", person.ID, map[string]any{"to": form}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved for "+person.Name+".")

	return web.Back()
}

// Destroy puts the person back on the rule for everyone.
func Destroy(r *web.Request) *web.Response {
	person, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("chat_allowances").WhereEq("user_id", person.ID).Delete(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "chat_person.removed", "user", person.ID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", person.Name+" follows the rule for everyone again.")

	return web.Back()
}
