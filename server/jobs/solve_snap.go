package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// SolveSnap has the AI explain a photographed question and find similar ones.
type SolveSnap struct {
	SnapID int64
}

func (SolveSnap) JobName() string { return "snaps.solve" }

func (SolveSnap) JobOptions() queue.Options {
	return queue.Options{Queue: StudentQueue, Tries: 1, Timeout: 5 * time.Minute}
}

func (j SolveSnap) Handle(ctx context.Context) error {
	return actions.SolveSnap(ctx, j.SnapID)
}
