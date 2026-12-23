package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// ScoreIELTSSpeaking transcribes and bands an IELTS Speaking test.
type ScoreIELTSSpeaking struct {
	SpeakingID int64
}

func (ScoreIELTSSpeaking) JobName() string { return "ielts-speakings.score" }

func (ScoreIELTSSpeaking) JobOptions() queue.Options {
	return queue.Options{Queue: StudentQueue, Tries: 1, Timeout: 10 * time.Minute}
}

func (j ScoreIELTSSpeaking) Handle(ctx context.Context) error {
	return actions.ScoreSpeaking(ctx, j.SpeakingID)
}

// Failed ends the request when the job was cut off, so its page never waits forever.
func (j ScoreIELTSSpeaking) Failed(ctx context.Context, err error) error {
	return actions.FailAI(ctx, actions.AISpeaking, j.SpeakingID, err)
}
