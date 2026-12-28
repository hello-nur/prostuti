package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

// WriteLessons works on one chapter that staff asked lessons for, and then asks for the next one. A chapter takes two
// turns when its pages of the textbook were not read yet. One at a time, so that students' own work gets its turn.
type WriteLessons struct{}

func (WriteLessons) JobName() string { return "chapters.write-lessons" }

const lessonsTimeout = 25 * time.Minute

func (WriteLessons) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: lessonsTimeout}
}

// lessonFacts is about how many letters of the notes go into one call.
const lessonFacts = 5000

// lessonTries is how often a chapter is tried while the AI is busy, once each time the scheduler runs.
const lessonTries = 24

// QueueLessons starts the writing when a chapter is waiting for it. The scheduler calls it too, for work that was cut off.
func QueueLessons(ctx context.Context) error {
	// The server went down while it wrote: a job ends well within this time.
	_, err := db.Table("lesson_drafts").WhereEq("status", models.BatchRunning).
		WhereLt("updated_at", date.Now(ctx).Add(-2*lessonsTimeout)).
		Update(ctx, db.Values{"status": models.BatchQueued, "updated_at": date.Now(ctx)})
	if err != nil {
		return err
	}
	waiting, err := db.Table("lesson_drafts").WhereEq("status", models.BatchQueued).Exists(ctx)
	if err != nil || !waiting {
		return err
	}
	_, err = queue.Dispatch(ctx, WriteLessons{})

	return err
}

func (WriteLessons) Handle(ctx context.Context) error {
	next := false
	_, err := cache.Lock("lessons.write", lessonsTimeout).Run(ctx, func(ctx context.Context) error {
		draft, err := model.Query[models.LessonDraft]().WhereEq("status", models.BatchQueued).OrderBy("updated_at").OrderBy("id").First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &draft, db.Values{"status": models.BatchRunning}); err != nil {
			return err
		}
		done, err := lessonTurn(ctx, draft)
		values := db.Values{"status": models.BatchQueued, "error": nil}
		if done {
			values["status"] = models.BatchDone
		}
		// While the AI is busy the other chapters would fail too, so the scheduler goes on later.
		busy := ai.Busy(err)
		next = !busy
		if err != nil {
			values["error"] = err.Error()
			if busy {
				values["tries"] = draft.Tries + 1
			}
			if !busy || draft.Tries+1 >= lessonTries {
				values["status"] = models.BatchFailed
			}
		}

		return model.Update(context.WithoutCancel(ctx), &draft, values)
	})
	if err != nil || !next {
		return err
	}

	return QueueLessons(ctx)
}

// Failed lets the chapter be asked for again when the job was cut off.
func (WriteLessons) Failed(ctx context.Context, err error) error {
	_, saved := db.Table("lesson_drafts").WhereEq("status", models.BatchRunning).
		Update(ctx, db.Values{"status": models.BatchFailed, "error": err.Error(), "updated_at": date.Now(ctx)})

	return saved
}

// lessonTurn reads the chapter's pages when nobody did yet, or else writes its lessons and reports that it is done.
func lessonTurn(ctx context.Context, draft models.LessonDraft) (bool, error) {
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, draft.ChapterID)
	if err != nil {
		return false, err
	}
	pages := chapter.QuestionPages(*chapter.Subject)
	if pages == nil {
		return false, errors.New("the chapter's pages in the textbook are not set")
	}
	note, err := model.Query[models.ChapterNote]().WhereEq("chapter_id", chapter.ID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return false, err
	}
	if err == nil && note.Of(*pages) {
		switch {
		case note.Status == models.BatchDone:
			return true, writeLessons(ctx, chapter, note, draft.UserID)
		case note.Status == models.BatchRunning && date.Now(ctx).Sub(note.UpdatedAt) < lessonsTimeout:
			return false, errors.New("the AI is reading this chapter for its questions right now: try again in a few minutes")
		}
	}

	note, err = orderReading(ctx, chapter)
	if err != nil {
		return false, err
	}
	failed, err := readNote(ctx, &note)

	return false, errors.Join(failed, err)
}

// writeLessons saves the lessons as a draft. It never touches a text that is already there.
func writeLessons(ctx context.Context, chapter models.Chapter, note models.ChapterNote, by *int64) error {
	client, err := services.AI(ctx)
	if err != nil {
		return err
	}
	if !client.Can(ai.PartLessons) {
		return ai.ErrNotConfigured
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	level, err := LevelName(ctx, chapter.SubjectID)
	if err != nil {
		return err
	}
	language := questionLanguage(chapter)
	exists, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapter.ID).WhereEq("version", language).Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("the chapter already has a text")
	}

	brief := ai.LessonBrief{Subject: chapter.Subject.NameEn, Level: level, Chapter: chapter.BothNames(models.EnglishVersion), Language: language}
	var body strings.Builder
	for _, facts := range splitFacts(note.Body, lessonFacts) {
		if over, err := actions.PoolOverBudget(ctx, client, cfg.Pool, ai.PartLessons); err != nil {
			return err
		} else if over {
			return ai.ErrBudget
		}
		brief.Facts = facts
		lessons, err := client.WriteLessons(ctx, brief)
		if err != nil {
			return fmt.Errorf("write lessons: %w", err)
		}
		// A lesson without its moving picture is still a lesson.
		at, steps, err := client.DrawSteps(ctx, brief, lessons)
		if errors.Is(err, ai.ErrBudget) || ctx.Err() != nil {
			return errors.Join(err, ctx.Err())
		}
		if err != nil {
			slog.WarnContext(ctx, "could not draw the steps of a lesson", "chapter", chapter.ID, "error", err)
		} else if at >= 0 {
			lessons[at].Body += "\n\n" + ai.StepsBlock(steps)
		}
		for _, l := range lessons {
			fmt.Fprintf(&body, "## %s\n\n%s\n\n", l.Title, l.Body)
			brief.Before = append(brief.Before, l.Title)
		}
	}
	_, created, err := model.FirstOrCreate[models.ChapterReading](ctx,
		db.Values{"chapter_id": chapter.ID, "version": language},
		db.Values{"body": strings.TrimSpace(body.String()), "published": false, "by_ai": true, "updated_by": by})
	if err == nil && !created {
		err = errors.New("someone wrote a text for the chapter meanwhile, and it was kept")
	}

	return err
}
