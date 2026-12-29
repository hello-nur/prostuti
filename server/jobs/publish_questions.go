package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// PublishQuestions goes through the questions that staff published all at once, a step at a time. Each step is saved, so a
// run that was cut off is taken up where it stopped.
type PublishQuestions struct {
	PublishID int64
}

func (PublishQuestions) JobName() string { return "questions.publish" }

func (PublishQuestions) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Timeout: 10 * time.Minute}
}

func (j PublishQuestions) Handle(ctx context.Context) error {
	for {
		if more, err := actions.PublishStep(ctx, j.PublishID); err != nil || !more {
			return err
		}
	}
}

// QueuePublishes is the scheduled task: it takes up a publish that stopped halfway.
func QueuePublishes(ctx context.Context) error {
	ids, err := actions.LostPublishes(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, PublishQuestions{PublishID: id}); err != nil {
			return err
		}
	}

	return nil
}
