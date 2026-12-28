package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/ai"
	"app/books"
	"app/models"
	"app/services"
	"app/settings"
)

// ReadBook has the AI read a chapter's pages of the textbook once and keeps its notes, which questions are written from.
type ReadBook struct {
	ChapterID int64
}

func (ReadBook) JobName() string { return "chapters.read-book" }

func (ReadBook) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 20 * time.Minute}
}

const (
	// pagesTogether is how many pages the AI reads in one call: with more, it starts to skip facts.
	pagesTogether = 6
	// fewestNotes is the shortest notes, in letters, that a chapter's questions can be written from.
	fewestNotes = 600
)

// QueueReading asks for a chapter's pages to be read. A reading of the same pages that was cut off goes on where it
// stopped; other pages start afresh.
func QueueReading(ctx context.Context, chapter models.Chapter) error {
	if _, err := orderReading(ctx, chapter); err != nil {
		return err
	}
	if _, err := queue.Dispatch(ctx, ReadBook{ChapterID: chapter.ID}); err != nil {
		_ = noteFailed(ctx, chapter.ID, err)
		return err
	}

	return nil
}

// orderReading readies the chapter's notes for a reading.
func orderReading(ctx context.Context, chapter models.Chapter) (models.ChapterNote, error) {
	pages := chapter.QuestionPages(*chapter.Subject)
	if pages == nil {
		return models.ChapterNote{}, errors.New("the chapter's pages in the textbook are not set")
	}
	note, err := model.Query[models.ChapterNote]().WhereEq("chapter_id", chapter.ID).First(ctx)
	switch {
	case db.IsNotFound(err):
		note = models.ChapterNote{ChapterID: chapter.ID, BookURL: pages.URL, FromPage: pages.From, ToPage: pages.To, ReadTo: pages.From - 1, Status: models.BatchQueued}
		err = model.Create(ctx, &note)
	case err == nil:
		values := db.Values{"status": models.BatchQueued, "error": nil}
		if !note.Of(*pages) || note.Status == models.BatchDone {
			values["book_url"], values["from_page"], values["to_page"], values["read_to"], values["body"] = pages.URL, pages.From, pages.To, pages.From-1, ""
		}
		err = model.Update(ctx, &note, values)
	}
	if err != nil {
		return note, fmt.Errorf("save chapter notes: %w", err)
	}

	return note, nil
}

func (j ReadBook) Handle(ctx context.Context) error {
	note, err := model.Query[models.ChapterNote]().WhereEq("chapter_id", j.ChapterID).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if note.Status != models.BatchQueued {
		return nil
	}

	_, err = readNote(ctx, &note)

	return err
}

// readNote reads the note's pages and saves how it went. It returns why the reading failed apart from its own errors.
func readNote(ctx context.Context, note *models.ChapterNote) (failed, err error) {
	if err := model.Update(ctx, note, db.Values{"status": models.BatchRunning}); err != nil {
		return nil, err
	}
	if failed := read(ctx, note); failed != nil {
		return failed, model.Update(context.WithoutCancel(ctx), note, db.Values{"status": models.BatchFailed, "error": failed.Error()})
	}

	return nil, model.Update(ctx, note, db.Values{"status": models.BatchDone, "error": nil})
}

// Failed lets the chapter be read again when the job was cut off.
func (j ReadBook) Failed(ctx context.Context, err error) error {
	return noteFailed(ctx, j.ChapterID, err)
}

func noteFailed(ctx context.Context, chapterID int64, reason error) error {
	_, err := db.Table("chapter_notes").WhereEq("chapter_id", chapterID).
		Update(ctx, db.Values{"status": models.BatchFailed, "error": reason.Error(), "updated_at": date.Now(ctx)})

	return err
}

func read(ctx context.Context, note *models.ChapterNote) error {
	client, err := services.AI(ctx)
	if err != nil {
		return err
	}
	if !client.ReadsBooks() {
		return ai.ErrNoReader
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, note.ChapterID)
	if err != nil {
		return err
	}
	level, err := LevelName(ctx, chapter.SubjectID)
	if err != nil {
		return err
	}
	pages := chapter.QuestionPages(*chapter.Subject)
	if pages == nil || !note.Of(*pages) {
		return errors.New("the chapter's pages in the textbook were changed: read it again")
	}

	brief := ai.BookBrief{
		Subject: chapter.Subject.NameEn, Level: level, Chapter: chapter.BothNames(models.EnglishVersion), Language: questionLanguage(chapter),
	}
	if note.ReadTo < note.ToPage {
		parts, err := cut(ctx, *chapter.Subject, *pages, note.ReadTo+1)
		if err != nil {
			return err
		}
		for _, p := range parts {
			if over, err := actions.PoolOverBudget(ctx, client, cfg.Pool); err != nil {
				return err
			} else if over {
				return ai.ErrBudget
			}
			text, err := client.ReadPages(ctx, brief, p.PDF)
			if err != nil {
				return fmt.Errorf("read pages %d to %d: %w", p.From, p.To, err)
			}
			if err := model.Update(ctx, note, db.Values{"body": note.Body + text, "read_to": p.To}); err != nil {
				return err
			}
		}
	}
	if len([]rune(note.Body)) < fewestNotes {
		// Reading on would find nothing: the next try starts from the first page.
		if err := model.Update(ctx, note, db.Values{"body": "", "read_to": note.FromPage - 1}); err != nil {
			return err
		}
		return errors.New("the AI found almost nothing about this chapter on its pages: check the first and last page")
	}

	return nil
}

// cut takes the chapter's pages from first on out of the book.
func cut(ctx context.Context, subject models.Subject, pages models.BookPages, first int) ([]books.Part, error) {
	dir := services.From(ctx).BooksDir
	file, err := books.Open(ctx, subject.BookCopy(pages.Version), dir, pages.DriveID())
	if err != nil {
		return nil, err
	}
	defer file.Close()
	parts, err := books.Cut(ctx, file, first, pages.To, pagesTogether)
	if err != nil {
		books.Forget(dir, pages.DriveID())
	}

	return parts, err
}
