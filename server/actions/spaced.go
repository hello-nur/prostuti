package actions

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// Reviewed updates spaced review for one answer given on day. A wrong answer puts the question back at step 1; a right
// answer to a question that is due moves it to the next step, and past the last step it is done. It reports whether the
// answer was a review, which pays XPReview.
func Reviewed(ctx context.Context, userID, questionID int64, correct bool, day time.Time) (bool, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return false, err
	}
	steps := cfg.Study.Steps()
	now := date.Now(ctx)

	if !correct {
		// Only MCQs come back for review: the Daily Dose and the mistakes list show one-bubble questions.
		_, err := db.Exec(ctx, `insert into review_items (user_id, question_id, step, due_on, created_at, updated_at)
			select ?, id, 1, ?, ?, ? from questions where id = ? and type = ?
			on conflict (user_id, question_id) do update set step = 1, due_on = excluded.due_on, done_at = null, updated_at = excluded.updated_at`,
			userID, day.AddDate(0, 0, steps[0]), now, now, questionID, models.MCQ)
		if err != nil {
			return false, fmt.Errorf("schedule review: %w", err)
		}
		return false, nil
	}

	item, err := model.Query[models.ReviewItem]().WhereEq("user_id", userID).WhereEq("question_id", questionID).
		WhereNull("done_at").Where("due_on", "<=", day).First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	next := db.Values{"step": item.Step + 1}
	if item.Step >= len(steps) {
		next["done_at"] = now
	} else {
		next["due_on"] = day.AddDate(0, 0, steps[item.Step])
	}
	if err := model.Update(ctx, &item, next); err != nil {
		return false, err
	}
	ref := "review:" + strconv.FormatInt(item.ID, 10) + ":" + strconv.Itoa(item.Step)

	return true, AwardXP(ctx, userID, models.XPReview, ref, cfg.Study.XPReview, day)
}

// reviewAttempt updates spaced review for every answer of a submitted mock or exam. An exam's mistakes start counting
// from the day it ends, so nothing about its questions shows before then.
func reviewAttempt(ctx context.Context, attempt *models.Attempt) error {
	day := Today(ctx)
	if attempt.ExamID != nil {
		exam, err := model.Find[models.Exam](ctx, *attempt.ExamID)
		if err != nil {
			return err
		}
		if exam.EndsAt != nil && DayOf(*exam.EndsAt).After(day) {
			day = DayOf(*exam.EndsAt)
		}
	}
	answers, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereNotNull("is_correct").Get(ctx)
	if err != nil {
		return err
	}
	for _, a := range answers {
		if _, err := Reviewed(ctx, attempt.UserID, a.QuestionID, *a.IsCorrect, day); err != nil {
			return err
		}
	}

	return nil
}

// ReviewOffline updates spaced review for answers the app recorded offline, each on the day it was given.
func ReviewOffline(ctx context.Context, attemptID int64) error {
	attempt, err := model.Find[models.Attempt](ctx, attemptID)
	if err != nil {
		return err
	}
	answers, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attemptID).WhereNotNull("is_correct").OrderBy("answered_at").Get(ctx)
	if err != nil {
		return err
	}
	for _, a := range answers {
		day := Today(ctx)
		if a.AnsweredAt != nil {
			day = DayOf(*a.AnsweredAt)
		}
		if _, err := Reviewed(ctx, attempt.UserID, a.QuestionID, *a.IsCorrect, day); err != nil {
			return err
		}
	}

	return nil
}

// DueReviews lists the student's review questions due by today, the longest waiting first.
func DueReviews(ctx context.Context, userID int64, limit int) ([]int64, error) {
	if limit <= 0 {
		return nil, nil
	}

	return db.Select[int64](ctx, `select ri.question_id from review_items ri join questions q on q.id = ri.question_id
		where ri.user_id = ? and ri.done_at is null and ri.due_on <= ? and q.status = ? and q.type = ?
		order by ri.due_on, ri.id limit ?`, userID, Today(ctx), models.Published, models.MCQ, limit)
}

// StartReview opens a practice set of the questions due for review today.
func StartReview(ctx context.Context, user *models.User, limit int) (*models.Attempt, error) {
	ids, err := DueReviews(ctx, user.ID, limit)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrNoQuestions
	}
	attempt := models.Attempt{
		UserID: user.ID, Mode: models.Practice, Title: "Review " + Today(ctx).Format("2 Jan"),
		Settings:  db.JSON[models.AttemptSettings]{V: models.AttemptSettings{Count: len(ids)}},
		StartedAt: date.Now(ctx), Total: len(ids),
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		return createAttempt(ctx, &attempt, ids)
	})
	if err != nil {
		return nil, fmt.Errorf("start review: %w", err)
	}

	return &attempt, nil
}
