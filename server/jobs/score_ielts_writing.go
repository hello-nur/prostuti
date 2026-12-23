package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// ScoreIELTSWriting has the AI band an IELTS Writing answer.
type ScoreIELTSWriting struct {
	WritingID int64
}

func (ScoreIELTSWriting) JobName() string { return "ielts-writings.score" }

func (ScoreIELTSWriting) JobOptions() queue.Options {
	return queue.Options{Queue: StudentQueue, Tries: 1, Timeout: 5 * time.Minute}
}

func (j ScoreIELTSWriting) Handle(ctx context.Context) error {
	return actions.ScoreIELTSWriting(ctx, j.WritingID)
}
