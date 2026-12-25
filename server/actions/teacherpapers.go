package actions

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNoMoreQuestions means every published question of the paper's chapters is on the paper already.
var ErrNoMoreQuestions = errors.New("no other question is ready for this paper")

// PickPaperQuestions picks published questions of a type for a paper, at random and evenly from its chapters, leaving out
// those already on it.
func PickPaperQuestions(ctx context.Context, paper *models.TeacherPaper, kind models.QuestionType, count int) ([]int64, error) {
	if count <= 0 {
		return nil, nil
	}
	pool := model.Query[models.Question]().WhereEq("status", models.Published).WhereEq("type", kind).WhereEq("subject_id", paper.SubjectID)
	if len(paper.ChapterIDs.V) > 0 {
		pool = pool.WhereIn("chapter_id", paper.ChapterIDs.V)
	}
	if len(paper.QuestionIDs.V) > 0 {
		pool = pool.WhereNotIn("id", paper.QuestionIDs.V)
	}

	return models.InVersion(pool, paper.Version).OrderByRaw("row_number() over (partition by chapter_id order by random()), random()").
		Limit(count).Pluck[int64](ctx, "id")
}

// AddPaperQuestion puts one more question of a type at the end of the paper.
func AddPaperQuestion(ctx context.Context, paper *models.TeacherPaper, kind models.QuestionType) error {
	picked, err := PickPaperQuestions(ctx, paper, kind, 1)
	if err != nil {
		return err
	}
	if len(picked) == 0 {
		return ErrNoMoreQuestions
	}

	return savePaperQuestions(ctx, paper, append(slices.Clone(paper.QuestionIDs.V), picked...))
}

// SwapPaperQuestion puts another question of the same type in the place of one the teacher does not want.
func SwapPaperQuestion(ctx context.Context, paper *models.TeacherPaper, question models.Question) error {
	picked, err := PickPaperQuestions(ctx, paper, question.Type, 1)
	if err != nil {
		return err
	}
	if len(picked) == 0 {
		return ErrNoMoreQuestions
	}
	ids := slices.Clone(paper.QuestionIDs.V)
	if i := slices.Index(ids, question.ID); i >= 0 {
		ids[i] = picked[0]
	}

	return savePaperQuestions(ctx, paper, ids)
}

// RemovePaperQuestion takes a question off the paper.
func RemovePaperQuestion(ctx context.Context, paper *models.TeacherPaper, questionID int64) error {
	ids := slices.DeleteFunc(slices.Clone(paper.QuestionIDs.V), func(id int64) bool { return id == questionID })

	return savePaperQuestions(ctx, paper, ids)
}

func savePaperQuestions(ctx context.Context, paper *models.TeacherPaper, ids []int64) error {
	return model.Update(ctx, paper, db.Values{"question_ids": db.JSON[[]int64]{V: ids}})
}
