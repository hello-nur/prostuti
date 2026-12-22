package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
)

// PrepareAIPractice writes fresh, examiner-checked questions for a student's AI practice set.
// The questions also join the review queue, so good ones can be published for everyone.
type PrepareAIPractice struct {
	AttemptID int64
}

func (PrepareAIPractice) JobName() string { return "attempts.prepare-ai-practice" }

func (PrepareAIPractice) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 10 * time.Minute}
}

func (j PrepareAIPractice) Handle(ctx context.Context) error {
	attempt, err := model.Find[models.Attempt](ctx, j.AttemptID)
	if err != nil {
		return err
	}
	if !attempt.IsPreparing() || len(attempt.Settings.V.ChapterIDs) == 0 {
		return nil
	}

	s := attempt.Settings.V
	questions, err := writePractice(ctx, s, &attempt.UserID)
	if err != nil {
		message := err.Error()
		if len(message) > 480 {
			message = message[:480] + "…"
		}
		return model.Update(ctx, &attempt, db.Values{"ai_status": models.AIFailed, "ai_error": message})
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		rows := make([]db.Values, len(questions))
		for i, q := range questions {
			rows[i] = db.Values{"attempt_id": attempt.ID, "question_id": q.ID, "position": i}
		}
		if err := db.Table("attempt_answers").Insert(ctx, rows...); err != nil {
			return err
		}

		values := db.Values{"ai_status": models.AIReady, "total": len(questions)}
		if attempt.DurationSeconds != nil {
			now := date.Now(ctx)
			values["started_at"] = now
			values["deadline_at"] = now.Add(time.Duration(*attempt.DurationSeconds) * time.Second)
		}

		return model.Update(ctx, &attempt, values)
	})
}

// writePractice spreads the request across the chosen chapters and writes each one.
// A chapter that fails doesn't sink the whole set; whatever passed is still saved.
func writePractice(ctx context.Context, s models.AttemptSettings, userID *int64) ([]*models.Question, error) {
	per := make([]int, len(s.ChapterIDs))
	for i := 0; i < s.Count; i++ {
		per[i%len(s.ChapterIDs)]++
	}
	difficulty := s.Difficulty
	if difficulty == 0 {
		difficulty = 3 // "Any" for AI means board-standard questions, not easy.
	}

	var saved []*models.Question
	var lastErr error
	for i, chapterID := range s.ChapterIDs {
		questions, err := writeChecked(ctx, order{
			chapterID:  chapterID,
			count:      per[i],
			difficulty: difficulty,
			language:   s.Language,
			userID:     userID,
		})
		if err != nil {
			lastErr = err
			continue
		}
		saved = append(saved, questions...)
	}

	if len(saved) == 0 {
		if lastErr != nil {
			return nil, fmt.Errorf("no questions saved: %w", lastErr)
		}
		return nil, errors.New("the AI wrote no questions that passed the checks")
	}
	return saved, nil
}
