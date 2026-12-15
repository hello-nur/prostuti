package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrNoQuestions = errors.New("there are no published questions for this selection yet")

type NewAttempt struct {
	Mode         models.AttemptMode
	Title        string
	TrackID      *int64
	SubjectIDs   []int64
	ChapterIDs   []int64
	TopicIDs     []int64
	Difficulty   int
	Board        string
	Year         int
	Count        int
	Minutes      int
	NegativeMark float64
}

// PublishedMCQs is the pool every practice and test draws from.
func PublishedMCQs() *model.Builder[models.Question] {
	return model.Query[models.Question]().WhereEq("status", models.Published).WhereEq("type", models.MCQ)
}

// FromBank keeps questions that appeared in the given board or year.
func FromBank(q *model.Builder[models.Question], board string, year int) *model.Builder[models.Question] {
	if board == "" && year == 0 {
		return q
	}

	sources := db.Table("question_sources").Select("question_id")
	if board != "" {
		sources = sources.WhereEq("board", board)
	}
	if year != 0 {
		sources = sources.WhereEq("year", year)
	}

	return q.WhereIn("id", sources)
}

// StartAttempt picks published questions the student has not answered before when it can, and starts the clock for a mock test.
func StartAttempt(ctx context.Context, user *models.User, in NewAttempt) (*models.Attempt, error) {
	base := PublishedMCQs()
	switch {
	case len(in.TopicIDs) > 0:
		base = base.WhereIn("topic_id", in.TopicIDs)
	case len(in.ChapterIDs) > 0:
		base = base.WhereIn("chapter_id", in.ChapterIDs)
	default:
		base = base.WhereIn("subject_id", in.SubjectIDs)
	}
	if in.Difficulty > 0 {
		base = base.WhereEq("difficulty", in.Difficulty)
	}
	base = FromBank(base, in.Board, in.Year)

	answered := db.Table("attempt_answers").
		Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
		WhereEq("attempts.user_id", user.ID).
		Select("attempt_answers.question_id")

	ids, err := base.WhereNotIn("id", answered).InRandomOrder().Limit(in.Count).Pluck[int64](ctx, "id")
	if err != nil {
		return nil, fmt.Errorf("pick new questions: %w", err)
	}
	if len(ids) < in.Count {
		more, err := base.WhereNotIn("id", ids).InRandomOrder().Limit(in.Count - len(ids)).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, fmt.Errorf("pick seen questions: %w", err)
		}
		ids = append(ids, more...)
	}
	if len(ids) == 0 {
		return nil, ErrNoQuestions
	}

	now := date.Now(ctx)
	attempt := models.Attempt{
		UserID:  user.ID,
		Mode:    in.Mode,
		Title:   in.Title,
		TrackID: in.TrackID,
		Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{
			SubjectIDs: in.SubjectIDs, ChapterIDs: in.ChapterIDs, TopicIDs: in.TopicIDs,
			Count: in.Count, Difficulty: in.Difficulty, Board: in.Board, Year: in.Year,
		}},
		NegativeMark: in.NegativeMark,
		StartedAt:    now,
		Total:        len(ids),
	}
	if in.Mode == models.Mock && in.Minutes > 0 {
		seconds := in.Minutes * 60
		deadline := now.Add(time.Duration(seconds) * time.Second)
		attempt.DurationSeconds = &seconds
		attempt.DeadlineAt = &deadline
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &attempt); err != nil {
			return err
		}

		rows := make([]db.Values, len(ids))
		for i, id := range ids {
			rows[i] = db.Values{"attempt_id": attempt.ID, "question_id": id, "position": i}
		}

		return db.Table("attempt_answers").Insert(ctx, rows...)
	})
	if err != nil {
		return nil, fmt.Errorf("start attempt: %w", err)
	}

	return &attempt, nil
}

var (
	ErrFinished     = errors.New("this test is already finished")
	ErrTimeUp       = errors.New("time is up for this test")
	ErrAlreadyGiven = errors.New("this question is already answered")
	ErrBadOption    = errors.New("that option does not belong to this question")
	ErrPreparing    = errors.New("the AI is still writing this practice set")
)

// Answer records the student's choice. Practice answers are final; mock answers may change until submission.
func Answer(ctx context.Context, attempt *models.Attempt, questionID, optionID int64) (*models.AttemptAnswer, error) {
	if attempt.IsFinished() {
		return nil, ErrFinished
	}
	if attempt.IsExpired(date.Now(ctx)) {
		return nil, ErrTimeUp
	}
	if attempt.IsPreparing() {
		return nil, ErrPreparing
	}

	answer, err := model.Query[models.AttemptAnswer]().
		WhereEq("attempt_id", attempt.ID).
		WhereEq("question_id", questionID).
		First(ctx)
	if err != nil {
		return nil, err
	}
	if attempt.RevealsAtOnce() && answer.OptionID != nil {
		return nil, ErrAlreadyGiven
	}

	option, err := model.Query[models.QuestionOption]().
		WhereEq("question_id", questionID).
		WhereEq("id", optionID).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrBadOption
	}
	if err != nil {
		return nil, err
	}

	correct := option.IsCorrect
	err = model.Update(ctx, &answer, db.Values{"option_id": option.ID, "is_correct": correct, "answered_at": date.Now(ctx)})
	if err != nil {
		return nil, err
	}

	if attempt.RevealsAtOnce() {
		if err := countAnswer(ctx, questionID, correct); err != nil {
			return nil, err
		}
		if err := Score(ctx, attempt); err != nil {
			return nil, err
		}
	}

	return &answer, nil
}

// Submit finishes the attempt and scores it with the attempt's negative marking.
func Submit(ctx context.Context, attempt *models.Attempt) error {
	if attempt.IsFinished() {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if attempt.Mode == models.Mock {
			answers, err := model.Query[models.AttemptAnswer]().
				WhereEq("attempt_id", attempt.ID).
				WhereNotNull("option_id").
				Get(ctx)
			if err != nil {
				return err
			}
			for _, a := range answers {
				if err := countAnswer(ctx, a.QuestionID, a.IsCorrect != nil && *a.IsCorrect); err != nil {
					return err
				}
			}
		}

		if err := Score(ctx, attempt); err != nil {
			return err
		}

		return model.Update(ctx, attempt, db.Values{"submitted_at": date.Now(ctx)})
	})
}

func Score(ctx context.Context, attempt *models.Attempt) error {
	correct, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereEq("is_correct", true).Count(ctx)
	if err != nil {
		return err
	}
	wrong, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereEq("is_correct", false).Count(ctx)
	if err != nil {
		return err
	}

	score := math.Round((float64(correct)-float64(wrong)*attempt.NegativeMark)*100) / 100

	return model.Update(ctx, attempt, db.Values{"correct": correct, "wrong": wrong, "score": score})
}

func countAnswer(ctx context.Context, questionID int64, correct bool) error {
	values := db.Values{"answered_count": db.Raw("answered_count + 1")}
	if correct {
		values["correct_count"] = db.Raw("correct_count + 1")
	}
	_, err := db.Table("questions").WhereEq("id", questionID).Update(ctx, values)

	return err
}
