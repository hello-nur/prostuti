// Package examquestions adds questions to an exam, by hand or picked at random from chapters, and removes or moves them.
package examquestions

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Pick struct {
	QuestionIDs []int64 `json:"question_ids"`
	SubjectIDs  []int64 `json:"subject_ids"`
	ChapterIDs  []int64 `json:"chapter_ids"`
	Difficulty  int     `json:"difficulty"`
	Count       int     `json:"count"`
}

func (f *Pick) Rules() validation.Rules {
	random := len(f.QuestionIDs) == 0

	return validation.For(f,
		rule.Field(&f.QuestionIDs, rule.Max(200), rule.Each(model.Exists[models.Question]())),
		rule.Field(&f.SubjectIDs, rule.When(random, rule.Required), rule.Max(20), rule.Each(model.Exists[models.Subject]())),
		rule.Field(&f.ChapterIDs, rule.Max(100), rule.Each(model.Exists[models.Chapter]())),
		rule.Field(&f.Difficulty, rule.Between(0, 5)),
		rule.Field(&f.Count, rule.When(random, rule.Required, rule.Between(1, 200))),
	)
}

func Store(r *web.Request) *web.Response {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Pick]()
	if err != nil {
		return web.Fail(err)
	}

	ids := form.QuestionIDs
	if len(ids) > 0 {
		ids, err = actions.PublishedMCQs().WhereIn("id", ids).Pluck[int64](r, "id")
		if err != nil {
			return web.Fail(err)
		}
		if len(ids) == 0 {
			return web.Invalid("question_ids", "Only published multiple-choice questions can go in an exam.")
		}
	} else {
		ids, err = actions.PickExamQuestions(r, &exam, form.SubjectIDs, form.ChapterIDs, form.Difficulty, form.Count)
		if err != nil {
			return web.Fail(err)
		}
		if len(ids) == 0 {
			return web.Invalid("count", "No more published questions match this choice.")
		}
	}

	current, err := current(r, exam.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetExamQuestions(r, &exam, append(current, ids...)); err != nil {
		return web.Fail(err)
	}

	added := len(ids)
	note := ""
	if len(form.QuestionIDs) == 0 && added < form.Count {
		note = fmt.Sprintf(" Only %d matched.", added)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Added %d questions.%s", added, note))

	return web.Back()
}

type Move struct {
	Position int `json:"position"`
}

func (f *Move) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Position, rule.Between(0, 1000)))
}

// Update moves one question to a new place in the exam.
func Update(r *web.Request) *web.Response {
	exam, item, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Move]()
	if err != nil {
		return web.Fail(err)
	}

	ids, err := current(r, exam.ID)
	if err != nil {
		return web.Fail(err)
	}
	order := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id != item.QuestionID {
			order = append(order, id)
		}
	}
	at := min(max(form.Position, 0), len(order))
	order = append(order[:at], append([]int64{item.QuestionID}, order[at:]...)...)

	if err := actions.SetExamQuestions(r, &exam, order); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	exam, item, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	ids, err := current(r, exam.ID)
	if err != nil {
		return web.Fail(err)
	}
	keep := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id != item.QuestionID {
			keep = append(keep, id)
		}
	}
	if err := actions.SetExamQuestions(r, &exam, keep); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Question removed from the exam.")

	return web.Back()
}

func find(r *web.Request) (models.Exam, models.ExamQuestion, error) {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return exam, models.ExamQuestion{}, err
	}
	item, err := model.Query[models.ExamQuestion]().WhereEq("exam_id", exam.ID).FromRouteBy(r, "question", "question_id")

	return exam, item, err
}

func current(r *web.Request, examID int64) ([]int64, error) {
	return model.Query[models.ExamQuestion]().WhereEq("exam_id", examID).OrderBy("position").OrderBy("id").Pluck[int64](r, "question_id")
}
