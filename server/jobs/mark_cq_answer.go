package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// MarkCQAnswer has the AI mark a student's written creative-question answer.
type MarkCQAnswer struct {
	AnswerID int64
}

func (MarkCQAnswer) JobName() string { return "cq-answers.mark" }

func (MarkCQAnswer) JobOptions() queue.Options {
	return queue.Options{Queue: StudentQueue, Tries: 1, Timeout: 5 * time.Minute}
}

func (j MarkCQAnswer) Handle(ctx context.Context) error {
	return actions.MarkCQAnswer(ctx, j.AnswerID)
}
