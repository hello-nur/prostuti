// Package admingroupfiles lets staff open a file on a study group post that was reported or hidden, and decide whether one
// group may have photos and files. Every look is in the audit log.
package admingroupfiles

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/groupfiles"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("file")
	if err != nil {
		return web.Fail(err)
	}
	file, data, err := actions.StaffGroupFile(r, int64(id))
	if err == nil {
		if err := actions.Audit(r, "study_group_file.read", "study_group_post", file.StudyGroupPostID, map[string]any{"file_id": file.ID}); err != nil {
			return web.Fail(err)
		}
	}

	return groupfiles.Answer(file, data, err).WithHeader("Cache-Control", "no-store")
}

// Form says what one group may do: auto follows the setting for all groups.
type Form struct {
	Files string `json:"files"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Files, rule.Required, rule.In("auto", "on", "off")))
}

func Update(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.StudyGroup](r, "study_group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	var files *bool
	if form.Files != "auto" {
		files = new(form.Files == "on")
	}
	if err := model.Update(r, &group, db.Values{"files": files}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study_group.files_set", "study_group", group.ID, map[string]any{"files": form.Files}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved for this group.")

	return web.Back()
}
