package reports

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewReport struct {
	QuestionID int64   `json:"question_id"`
	Reason     string  `json:"reason"`
	Note       *string `json:"note"`
}

func (f *NewReport) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QuestionID, rule.Required, model.Exists[models.Question]()),
		rule.Field(&f.Reason, rule.Required, rule.In(models.ReportReasons...)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewReport]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := actions.ReportQuestion(r, form.QuestionID, &user.ID, form.Reason, form.Note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Thanks! A reviewer will check this question.")

	return web.Back()
}
