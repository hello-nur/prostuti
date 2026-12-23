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

// Failed ends the request when the job was cut off, so its page never waits forever.
func (j ScoreIELTSWriting) Failed(ctx context.Context, err error) error {
	return actions.FailAI(ctx, actions.AIWriting, j.WritingID, err)
}
