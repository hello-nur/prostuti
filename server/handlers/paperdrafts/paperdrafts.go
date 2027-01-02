// Package paperdrafts takes past papers that were typed up and solved elsewhere. Their questions wait on the paper's page,
// for staff only, until someone authorizes its reuse rights.
package paperdrafts

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminquestionpapers"
	"app/models"
)

// MaxMB is the largest file, in megabytes.
const MaxMB = 5

type Upload struct {
	File *web.Upload `json:"file"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Extensions("json"), rule.Max(MaxMB*1024)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	prepared, err := actions.ReadPreparedPaper(r, file)
	if err != nil {
		return web.Invalid("file", sentence(err))
	}
	subject := int64(0)
	if prepared.Subject != "" {
		found, err := model.Query[models.Subject]().WhereEq("slug", prepared.Subject).First(r)
		if err != nil {
			return web.Fail(err)
		}
		subject = found.ID
	}
	if denied := adminquestionpapers.CanManageSubject(r, subject); denied != nil {
		return denied
	}

	paper, err := actions.SavePaperDraft(r, prepared)
	if errors.Is(err, actions.ErrPaperAdded) {
		return web.Invalid("file", sentence(err))
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "question_paper.prepared", "question_paper", paper.ID, map[string]any{
		"source_key": paper.SourceKey, "questions": len(prepared.Questions),
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d questions are waiting on this paper. Students cannot see them.", len(prepared.Questions)))

	return web.RedirectRoute("admin.question-papers.show", "question_paper", paper.ID)
}

// Update sends the waiting questions to the review queue.
func Update(r *web.Request) *web.Response {
	paper, err := adminquestionpapers.Scoped(r)
	if err != nil {
		return web.Fail(err)
	}
	if denied := adminquestionpapers.CanManageSubject(r, adminquestionpapers.SubjectID(paper)); denied != nil {
		return denied
	}
	added, err := actions.AddPaperDraft(r, paper, models.CurrentUser(r).ID, false)
	if errors.Is(err, actions.ErrPaperRights) {
		return web.Invalid("paper", "Settle the paper's rights first, or publish it.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "question_paper.questions_added", "question_paper", paper.ID, map[string]any{"questions": added}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d questions sent to the review queue.", added))

	return web.Back()
}

func sentence(err error) string {
	text := err.Error()

	return strings.ToUpper(text[:1]) + text[1:] + "."
}
