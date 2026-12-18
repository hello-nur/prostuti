// Package exammerits publishes a live exam's merit list, which then stays exactly as it was published.
package exammerits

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
	switch {
	case exam.Kind != models.LiveExam:
		return web.Invalid("merit", "Mock exams rank students as they finish; only live exams have a merit list.")
	case exam.MeritPublishedAt != nil:
		return web.Invalid("merit", "The merit list is already published and cannot change.")
	case exam.EndsAt == nil || date.Now(r).Before(*exam.EndsAt):
		return web.Invalid("merit", "Publish the merit list after the exam ends, so every sitting is in it.")
	}

	if err := actions.PublishMerit(r, &exam, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	ranked, err := model.Query[models.ExamMerit]().WhereEq("exam_id", exam.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "exam.merit_published", "exam", exam.ID, map[string]any{"ranked": ranked}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Merit list published. Students now see their ranks.")

	return web.Back()
}
