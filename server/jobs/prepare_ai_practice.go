package jobs

import (
	"context"
	"time"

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
	return queue.Options{Tries: 1, Timeout: 5 * time.Minute}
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
	questions, err := writeChecked(ctx, order{s.ChapterIDs[0], s.Count, max(s.Difficulty, 1), s.Language, &attempt.UserID, nil})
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

		return model.Update(ctx, &attempt, db.Values{"ai_status": models.AIReady, "total": len(questions)})
	})
}
