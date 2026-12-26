package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

// PrepareAIPractice makes a student's AI set: past exam questions and checked AI questions they have not met come first,
// at once, and the AI writes the rest. New questions also join the review queue, so good ones can be published for everyone.
type PrepareAIPractice struct {
	AttemptID int64
}

func (PrepareAIPractice) JobName() string { return "attempts.prepare-ai-practice" }

func (PrepareAIPractice) JobOptions() queue.Options {
	return queue.Options{Queue: StudentQueue, Tries: 1, Timeout: 10 * time.Minute}
}

func (j PrepareAIPractice) Handle(ctx context.Context) error {
	attempt, err := model.Find[models.Attempt](ctx, j.AttemptID)
	if err != nil {
		return err
	}
	if !attempt.IsPreparing() || len(attempt.Settings.V.ChapterIDs) == 0 {
		return nil
	}

	wrote, reason := prepareSet(ctx, &attempt)
	if err := actions.CloseAISet(ctx, attempt.ID, reason); err != nil {
		return err
	}
	if wrote {
		// Next time the AI knows what board papers asked. This student does not wait for it.
		return lookForPapers(ctx, attempt.Settings.V.ChapterIDs)
	}

	return nil
}

// Failed closes the set when the job was cut off, so its page never loads forever.
func (j PrepareAIPractice) Failed(ctx context.Context, err error) error {
	return actions.CloseAISet(ctx, j.AttemptID, err)
}
