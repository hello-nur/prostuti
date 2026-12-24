package jobs

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/catalog"
	"app/models"
)

// CutBooks cuts one of our copies of the textbooks into single pages, so that a student loads only the pages they open,
// and then asks for the next one. One book at a time, because a large one needs some hundred megabytes of memory.
type CutBooks struct{}

func (CutBooks) JobName() string { return "books.cut" }

const (
	cutTimeout = 10 * time.Minute
	cutProblem = "books.cut.problem"
	cutNow     = "books.cut.now"
)

func (CutBooks) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: cutTimeout}
}

// QueueCutBooks starts the cutting when a copy is waiting for it, however the file came to the server.
func QueueCutBooks(ctx context.Context) error {
	waiting, err := uncut(ctx)
	if err != nil || len(waiting) == 0 {
		return err
	}
	_, err = queue.Dispatch(ctx, CutBooks{})

	return err
}

// CutProblem is what stopped the server from cutting a book the last time, such as a folder it may not write to, or "".
func CutProblem(ctx context.Context) (string, error) {
	problem, _, err := cache.Get[string](ctx, cutProblem)

	return problem, err
}

// CuttingNow is the file name of the copy that is being cut, or "".
func CuttingNow(ctx context.Context) (string, error) {
	file, _, err := cache.Get[string](ctx, cutNow)

	return file, err
}

func (CutBooks) Handle(ctx context.Context) error {
	more := false
	_, err := cache.Lock("books.cut", cutTimeout).Run(ctx, func(ctx context.Context) error {
		waiting, err := uncut(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = cache.Forget(context.WithoutCancel(ctx), cutNow) }()
		problem := ""
		for i, c := range waiting {
			if err := cache.Put(ctx, cutNow, c.subject.BookFile(c.version), cutTimeout); err != nil {
				return err
			}
			err := catalog.CutBook(ctx, c.subject, c.version, c.copy)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == nil {
				more = i+1 < len(waiting)
				break
			}
			// The server is at fault, not the book: staff see why, the other books go on, and this one is tried again.
			slog.WarnContext(ctx, "could not cut a textbook into pages", "file", c.subject.BookFile(c.version), "error", err)
			problem = c.subject.BookFile(c.version) + ": " + err.Error()
		}
		if problem == "" {
			return cache.Forget(ctx, cutProblem)
		}

		return cache.Put(ctx, cutProblem, problem, time.Hour)
	})
	if err != nil || !more {
		return err
	}
	_, err = queue.Dispatch(ctx, CutBooks{})

	return err
}

type copied struct {
	subject       models.Subject
	version, copy string
}

// uncut are our copies that were not cut into pages yet.
func uncut(ctx context.Context) ([]copied, error) {
	subjects, err := model.Query[models.Subject]().OrderBy("sort").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	var list []copied
	for _, s := range subjects {
		for _, b := range s.Books(models.BanglaVersion) {
			copy, err := catalog.BookCopy(ctx, s, b.Version)
			if err != nil {
				return nil, err
			}
			if copy == "" {
				continue
			}
			cut, err := catalog.BookCut(ctx, s, b.Version, copy)
			if err != nil {
				return nil, err
			}
			if cut == nil {
				list = append(list, copied{s, b.Version, copy})
			}
		}
	}

	return list, nil
}
