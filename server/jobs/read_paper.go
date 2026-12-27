package jobs

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

// ReadPaper has the AI find one board paper on the web and note which topics it asked. It runs once for a paper, on the
// site's own key, and every student's new questions are then written on what boards asked most.
type ReadPaper struct {
	PaperID int64
}

func (ReadPaper) JobName() string { return "papers.read-topics" }

func (ReadPaper) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 8 * time.Minute}
}

// QueuePaper asks for the next unread board paper of a subject, and reports whether there was one.
func QueuePaper(ctx context.Context, subjectID int64) (bool, error) {
	paper, err := actions.NextAskedPaper(ctx, subjectID)
	if err != nil || paper == nil {
		return false, err
	}
	if _, err := queue.Dispatch(ctx, ReadPaper{PaperID: paper.ID}); err != nil {
		_ = paperFailed(ctx, paper.ID, err)
		return false, err
	}

	return true, nil
}

// lookForPapers asks for one more paper of each chapter's subject, within the day's limit.
func lookForPapers(ctx context.Context, chapterIDs []int64) error {
	cfg, err := settings.Get(ctx)
	if err != nil || cfg.AskedPapersPerDay == 0 {
		return err
	}
	client, err := services.AI(ctx)
	if err != nil || !client.Browses() {
		return err
	}
	if spent, err := actions.PoolDaySpent(ctx, cfg.Pool); err != nil || spent {
		return err
	}
	subjects, err := model.Query[models.Chapter]().WhereIn("id", chapterIDs).Pluck[int64](ctx, "subject_id")
	if err != nil {
		return err
	}
	slices.Sort(subjects)
	for _, id := range slices.Compact(subjects) {
		today, err := actions.AskedPapersToday(ctx)
		if err != nil || today >= cfg.AskedPapersPerDay {
			return err
		}
		if _, err := QueuePaper(ctx, id); err != nil {
			return err
		}
	}

	return nil
}

func (j ReadPaper) Handle(ctx context.Context) error {
	paper, err := model.Query[models.AskedPaper]().With("subject").WhereEq("id", j.PaperID).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || paper.Status != models.BatchQueued {
		return err
	}
	if err := model.Update(ctx, &paper, db.Values{"status": models.BatchRunning}); err != nil {
		return err
	}
	if err := readPaper(ctx, &paper); err != nil {
		return paperFailed(ctx, paper.ID, err)
	}

	return nil
}

// Failed lets the paper be looked for again when the job was cut off.
func (j ReadPaper) Failed(ctx context.Context, err error) error {
	return paperFailed(ctx, j.PaperID, err)
}

func paperFailed(ctx context.Context, id int64, reason error) error {
	_, err := model.Query[models.AskedPaper]().WhereEq("id", id).Update(ctx, db.Values{"status": models.BatchFailed, "error": reason.Error()})

	return err
}

func readPaper(ctx context.Context, paper *models.AskedPaper) error {
	client, err := services.AI(ctx)
	if err != nil {
		return err
	}
	if !client.Configured() {
		return ai.ErrNotConfigured
	}
	chapters, brief, err := actions.PaperChapters(ctx, paper.SubjectID)
	if err != nil {
		return err
	}
	found, err := client.ReadPaper(ctx, ai.PaperBrief{
		Exam: paper.Exam, Subject: paper.Subject.NameEn, SubjectBn: paper.Subject.NameBn, Board: paper.Board, Year: paper.Year, Chapters: brief,
	})
	if err != nil {
		return err
	}

	return actions.SaveAskedTopics(ctx, paper, chapters, found)
}
