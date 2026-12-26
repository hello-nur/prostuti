// Package grouptasks is a study group's plan for the week: chapters the leader sets and members tick off.
package grouptasks

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/models"
)

type Form struct {
	ChapterID int64 `json:"chapter_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()))
}

func Store(r *web.Request) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AddGroupTask(r, &group, form.ChapterID); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "")
}

type Tick struct {
	Done bool `json:"done"`
}

// Update ticks a chapter off for one member.
func Update(r *web.Request) *web.Response {
	group, resp := studygroups.Mine(r)
	if resp != nil {
		return resp
	}
	task, err := find(r, group)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Tick]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TickGroupTask(r, models.CurrentUser(r).ID, task.ID, form.Done); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "")
}

func Destroy(r *web.Request) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	task, err := find(r, group)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "")
}

func find(r *web.Request, group models.StudyGroup) (models.StudyGroupTask, error) {
	return model.Query[models.StudyGroupTask]().WhereEq("study_group_id", group.ID).FromRoute(r, "task")
}
