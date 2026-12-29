// Package questionpublishes publishes every question of a filter at once, in the background, and takes that back.
package questionpublishes

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/permissions"
)

type Form struct {
	actions.QuestionFilters
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(actions.BulkStatuses...)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	publish, err := actions.PublishAll(r, form.QuestionFilters)
	if errors.Is(err, actions.ErrPublishBusy) {
		return web.Invalid("status", "Another group of questions is on its way. Wait until it is done.")
	}
	if errors.Is(err, actions.ErrNothingToPublish) {
		return web.Invalid("status", "No question matches these filters any more.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.PublishQuestions{PublishID: publish.ID}); err != nil {
		return web.Fail(err)
	}
	err = actions.Audit(r, "questions.all_published", "", 0, map[string]any{"publish": publish.ID, "questions": publish.Total, "filters": form.QuestionFilters})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d questions go to students now. You can leave this page.", publish.Total))

	return web.Back()
}

// Destroy takes the questions of a publish back from students.
func Destroy(r *web.Request) *web.Response {
	publish, err := model.FromRoute[models.QuestionPublish](r, "publish")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	access, err := user.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, everywhere := access.Scopes(permissions.QuestionsPublish); !everywhere && (publish.UserID == nil || *publish.UserID != user.ID) {
		return web.Fail(web.Errorf(http.StatusForbidden, "Someone else published these questions."))
	}
	err = actions.UndoPublish(r, publish)
	if errors.Is(err, actions.ErrPublishUndone) {
		inertia.Flash(r, "toast", "This is already undone.")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.PublishQuestions{PublishID: publish.ID}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "questions.publish_undone", "", 0, map[string]any{"publish": publish.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The questions are being taken back from students.")

	return web.Back()
}
