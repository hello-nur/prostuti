// Package exampublications shows an exam to students, or hides it from them again.
package exampublications

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return web.Fail(err)
	}
	questions, err := model.Query[models.ExamQuestion]().WhereEq("exam_id", exam.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if questions == 0 {
		return web.Invalid("publish", "Add at least one question before publishing.")
	}
	if exam.Kind == models.LiveExam && exam.EndsAt != nil && !date.Now(r).Before(*exam.EndsAt) {
		// An exam that was sat may come back after it was hidden, so its students can see their answers.
		sat, err := model.Query[models.Attempt]().WhereEq("exam_id", exam.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !sat {
			return web.Invalid("publish", "The closing time has passed. Set a new time in Settings, then publish.")
		}
	}

	return setStatus(r, &exam, models.ExamPublished, "Exam published. Students can see it now.")
}

func Destroy(r *web.Request) *web.Response {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return web.Fail(err)
	}

	return setStatus(r, &exam, models.ExamDraft, "Exam hidden. It is a draft again.")
}

func setStatus(r *web.Request, exam *models.Exam, status models.ExamStatus, toast string) *web.Response {
	was := exam.Status
	if err := actions.SetExamStatus(r, exam, status, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if was != status {
		changes := map[string]any{"status": map[string]any{"from": was, "to": status}}
		if err := actions.Audit(r, "exam.updated", "exam", exam.ID, changes); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
