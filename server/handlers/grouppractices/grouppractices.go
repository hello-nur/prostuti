// Package grouppractices starts a set of questions that every member of a study group answers.
package grouppractices

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/board"
	"app/handlers/studygroups"
	"app/models"
)

type Form struct {
	SubjectID int64  `json:"subject_id"`
	ChapterID *int64 `json:"chapter_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SubjectID, rule.Required))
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
	allowed, err := board.Allows(r, form.SubjectID, form.ChapterID)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Invalid("subject_id", "Pick one of your subjects. · তোমার একটি বিষয় বেছে নাও।")
	}
	if err := actions.StartGroupPractice(r, models.CurrentUser(r), &group, form.SubjectID, form.ChapterID); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "The practice is open for everyone. · সবার জন্য অনুশীলন খোলা হয়েছে।")
}
