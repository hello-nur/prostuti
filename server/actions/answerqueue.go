package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/settings"
)

// AnswerCheckTimeout is the longest one run over the queue of Admin → Fix wrong answers may take.
const AnswerCheckTimeout = 9 * time.Minute

const (
	answerRunKey   = "answer-checks:run"
	answerAskedKey = "answer-checks:asked"
	// answerRunKept is how long the site remembers the last run.
	answerRunKept = 30 * 24 * time.Hour
	// answerRetry is how often the scheduler starts a queue that stopped, as in commands/schedule.go.
	answerRetry = 10 * time.Minute
	// answerLate is how long after its time a start or a retry counts as missing.
	answerLate = 10 * time.Minute
)

// AnswerStop is why the queue is not moving.
type AnswerStop string

const (
	// AnswerNext means a run is about to start.
	AnswerNext AnswerStop = "next"
	// AnswerDay and AnswerMonth mean the AI tokens for a day or the month are used up.
	AnswerDay   AnswerStop = "day"
	AnswerMonth AnswerStop = "month"
	// AnswerLimited means the AI service's own limit is used up.
	AnswerLimited AnswerStop = "limited"
	// AnswerBusy means an AI service is overloaded or took too long.
	AnswerBusy AnswerStop = "busy"
	// AnswerFailed means the AI service gave an error.
	AnswerFailed AnswerStop = "failed"
	// AnswerCut means the last run never came to its end, such as when the server restarted.
	AnswerCut AnswerStop = "cut"
	// AnswerNoKey, AnswerNoWorker and AnswerNoScheduler need a person.
	AnswerNoKey       AnswerStop = "no_key"
	AnswerNoWorker    AnswerStop = "no_worker"
	AnswerNoScheduler AnswerStop = "no_scheduler"
)

// AnswerRun is the last run over the queue.
type AnswerRun struct {
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Stop       AnswerStop `json:"stop"`
	Error      string     `json:"error"`
	// FreeAt is when the AI service said to come back.
	FreeAt *time.Time `json:"free_at"`
}

// AnswerQueue tells staff whether the AI works on their questions, and if not, why and what happens next.
type AnswerQueue struct {
	// State is running, waiting (it goes on by itself) or stopped (a person must do something).
	State  string     `json:"state"`
	Reason AnswerStop `json:"reason"`
	Error  string     `json:"error"`
	// StartedAt is when the run began that is going on now.
	StartedAt *time.Time `json:"started_at"`
	// TriedAt is when the last run began.
	TriedAt *time.Time `json:"tried_at"`
	// LastAt is when the AI last finished a question.
	LastAt *time.Time `json:"last_at"`
	NextAt *time.Time `json:"next_at"`
	// Used of Limit tokens went in the last 24 hours, and FreeAt is about when there is room again.
	Used   int        `json:"used"`
	Limit  int        `json:"limit"`
	FreeAt *time.Time `json:"free_at"`
}

// AnswerRunAsked notes that a run was put in the worker's queue. The first note stays until a run starts, so a worker that
// does not come shows.
func AnswerRunAsked(ctx context.Context) error {
	run, asked, err := answerRun(ctx)
	if err != nil {
		return err
	}
	if asked != nil && (run == nil || run.StartedAt.Before(*asked)) {
		return nil
	}

	return cache.Put(ctx, answerAskedKey, date.Now(ctx), answerRunKept)
}

// StartAnswerRun notes that a run began, and returns the func that notes how it ended.
func StartAnswerRun(ctx context.Context) (func(stop AnswerStop, failure error) error, error) {
	run := AnswerRun{StartedAt: date.Now(ctx)}
	if err := cache.Put(ctx, answerRunKey, run, answerRunKept); err != nil {
		return nil, err
	}

	return func(stop AnswerStop, failure error) error {
		// A run whose time is up still notes that.
		ctx := context.WithoutCancel(ctx)
		now := date.Now(ctx)
		run.FinishedAt, run.Stop = &now, stop
		if failure != nil {
			run.Stop, run.Error = AnswerFailed, Shorten(failure.Error(), 1500)
			if ai.Down(failure) {
				run.Stop = AnswerBusy
			}
			if errors.Is(failure, ai.ErrBudget) {
				run.Stop, run.Error = AnswerMonth, ""
			}
			var limited *ai.RateLimited
			if errors.As(failure, &limited) {
				at := now.Add(limited.Wait)
				run.Stop, run.FreeAt = AnswerLimited, &at
			}
		}

		return cache.Put(ctx, answerRunKey, run, answerRunKept)
	}, nil
}

func answerRun(ctx context.Context) (run *AnswerRun, asked *time.Time, err error) {
	r, found, err := cache.Get[AnswerRun](ctx, answerRunKey)
	if err != nil {
		return nil, nil, fmt.Errorf("load the last answer run: %w", err)
	}
	if found {
		run = &r
	}
	a, found, err := cache.Get[time.Time](ctx, answerAskedKey)
	if err != nil {
		return nil, nil, fmt.Errorf("load the last answer run: %w", err)
	}
	if found {
		asked = &a
	}

	return run, asked, nil
}

// AnswerQueueNow is the state of the queue, or nil when nothing waits in it.
func AnswerQueueNow(ctx context.Context, configured bool) (*AnswerQueue, error) {
	waiting, err := AnswersWait(ctx)
	if err != nil || !waiting {
		return nil, err
	}
	run, asked, err := answerRun(ctx)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	next := now.Truncate(answerRetry).Add(answerRetry)
	q := &AnswerQueue{State: "waiting", NextAt: &next}
	q.LastAt, err = db.SelectOne[*time.Time](ctx, "select max(updated_at) from answer_checks where result in (?, ?, ?)",
		models.CheckAgreed, models.CheckFixed, models.CheckUnsure)
	if err != nil {
		return nil, fmt.Errorf("find the last answer check: %w", err)
	}
	if run != nil {
		q.TriedAt = &run.StartedAt
	}
	stopped := func(why AnswerStop) (*AnswerQueue, error) {
		q.State, q.Reason, q.NextAt = "stopped", why, nil
		return q, nil
	}
	switch {
	case !configured:
		return stopped(AnswerNoKey)
	case run != nil && run.FinishedAt == nil && now.Sub(run.StartedAt) < AnswerCheckTimeout:
		q.State, q.StartedAt, q.NextAt = "running", &run.StartedAt, nil
		return q, nil
	case asked != nil && (run == nil || run.StartedAt.Before(*asked)):
		if now.Sub(*asked) > answerLate {
			return stopped(AnswerNoWorker)
		}
		q.Reason, q.NextAt = AnswerNext, nil
		return q, nil
	case run == nil:
		q.Reason = AnswerNext
		return q, nil
	}
	ended := run.StartedAt.Add(AnswerCheckTimeout)
	if run.FinishedAt != nil {
		ended = *run.FinishedAt
	}
	if now.Sub(ended) > answerRetry+answerLate {
		return stopped(AnswerNoScheduler)
	}
	switch {
	case run.FinishedAt == nil:
		q.Reason = AnswerCut
	case run.Stop == "":
		q.Reason = AnswerNext
	default:
		q.Reason, q.Error, q.FreeAt = run.Stop, run.Error, run.FreeAt
	}
	if q.Reason == AnswerDay {
		cfg, err := settings.Get(ctx)
		if err != nil {
			return nil, err
		}
		q.Limit = cfg.Pool.DailyTokens
		if q.Used, q.FreeAt, err = dayFreeAt(ctx, q.Limit); err != nil {
			return nil, err
		}
	}

	return q, nil
}

// AnswersWait reports whether questions that staff sent to the AI wait for it.
func AnswersWait(ctx context.Context) (bool, error) {
	return model.Query[models.AnswerCheck]().WhereEq("result", models.CheckWaiting).Exists(ctx)
}

// AnswersFirst reports whether the automatic checks of packs stand back, because questions that staff sent wait: both at once
// use up the AI's limit a minute. It holds for a day, so a queue that is stuck does not stop them for good.
func AnswersFirst(ctx context.Context) (bool, error) {
	return model.Query[models.AnswerCheck]().WhereEq("result", models.CheckWaiting).
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).Exists(ctx)
}

// dayFreeAt is what pools used in the last 24 hours, and when enough of it is a day old to be under the limit again.
func dayFreeAt(ctx context.Context, limit int) (int, *time.Time, error) {
	rows, err := db.Select[struct {
		Tokens    int       `db:"tokens"`
		CreatedAt time.Time `db:"created_at"`
	}](ctx, "select tokens, created_at from ai_requests where purpose = any(?) and provider = any(?) and created_at >= ? and tokens > 0 order by created_at, id",
		dayPurposes, onTokens, date.Now(ctx).Add(-24*time.Hour))
	if err != nil {
		return 0, nil, fmt.Errorf("load today's AI tokens: %w", err)
	}
	used := 0
	for _, r := range rows {
		used += r.Tokens
	}
	left := used
	for _, r := range rows {
		if left < limit {
			break
		}
		if left -= r.Tokens; left < limit {
			at := r.CreatedAt.Add(24 * time.Hour)
			return used, &at, nil
		}
	}

	return used, nil, nil
}
