// Package teacherpaperquestions changes the questions on a teacher's paper: add one, swap one for another, or remove one.
package teacherpaperquestions

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/teacherpapers"
	"app/lang"
	"app/models"
)

// Most is the largest number of questions on one paper.
const Most = 115

type Form struct {
	Type string `json:"type"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.Required, rule.In(string(models.MCQ), string(models.CQ))))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	return change(r, "paper.question_added", func(ctx context.Context, paper *models.TeacherPaper) error {
		if len(paper.QuestionIDs.V) >= Most {
			return actions.ErrNoMoreQuestions
		}

		return actions.AddPaperQuestion(ctx, paper, models.QuestionType(form.Type))
	})
}

func Update(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}

	return change(r, "paper.question_swapped", func(ctx context.Context, paper *models.TeacherPaper) error {
		if !slices.Contains(paper.QuestionIDs.V, question.ID) {
			return nil
		}

		return actions.SwapPaperQuestion(ctx, paper, question)
	})
}

func Destroy(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}

	return change(r, "paper.question_removed", func(ctx context.Context, paper *models.TeacherPaper) error {
		return actions.RemovePaperQuestion(ctx, paper, question.ID)
	})
}

// change runs one change on the teacher's own paper while no other change can touch it, and records it.
func change(r *web.Request, action string, do func(ctx context.Context, paper *models.TeacherPaper) error) *web.Response {
	mine, err := teacherpapers.Mine(r).FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		paper, err := model.Query[models.TeacherPaper]().LockForUpdate().Find(ctx, mine.ID)
		if err != nil {
			return err
		}
		if err := do(ctx, &paper); err != nil {
			return err
		}

		return actions.AuditIn(ctx, r, action, "teacher_paper", paper.ID, map[string]any{"questions": len(paper.QuestionIDs.V)})
	})
	if errors.Is(err, actions.ErrNoMoreQuestions) {
		lang.Flash(r, "toast", "No other question is ready in these chapters.")

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
