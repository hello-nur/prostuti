package jobs

import (
	"context"
	"errors"
	"fmt"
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

// CheckPacks has the AI solve the questions of packs that wait for it. Where its answer is the pack's, students get the
// question; otherwise a reviewer does. The chapters with the fewest questions go first.
type CheckPacks struct{}

func (CheckPacks) JobName() string { return "questions.check-packs" }

const checkTimeout = 9 * time.Minute

func (CheckPacks) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: checkTimeout}
}

const (
	// checkRounds keeps one run short of the scheduler's next.
	checkRounds = 5
	// checkSize is how many questions one call solves: it fits a free AI plan's limit on tokens a minute.
	checkSize = 10
)

// QueuePackChecks is the scheduled task: it starts the checking while questions wait and there is an AI to ask.
func QueuePackChecks(ctx context.Context) error {
	client, err := services.AI(ctx)
	if err != nil || !client.Can(ai.PartPacks) {
		return err
	}
	if first, err := actions.AnswersFirst(ctx); err != nil || first {
		return err
	}
	chapter, err := nextToCheck(ctx)
	if err != nil || chapter == 0 {
		return err
	}
	_, err = queue.Dispatch(ctx, CheckPacks{})

	return err
}

func (CheckPacks) Handle(ctx context.Context) error {
	_, err := cache.Lock("questions.check-packs", checkTimeout).Run(ctx, func(ctx context.Context) error {
		client, err := services.AI(ctx)
		if err != nil || !client.Can(ai.PartPacks) {
			return err
		}
		cfg, err := settings.Get(ctx)
		if err != nil {
			return err
		}
		for range checkRounds {
			chapter, err := nextToCheck(ctx)
			if err != nil || chapter == 0 {
				return err
			}
			if over, err := actions.PoolOverBudget(ctx, client, cfg.Pool, ai.PartPacks); err != nil || over {
				return err
			}
			if spent, err := actions.CheckDaySpent(ctx, client, cfg.Pool); err != nil || spent {
				return err
			}
			if err := actions.PartTurn(ctx, client, cfg.Pool, ai.PartPacks); err != nil {
				if errors.Is(err, actions.ErrPoolDay) {
					return nil
				}
				return err
			}
			if err := checkChapter(ctx, client, chapter); err != nil {
				return err
			}
		}

		return nil
	})

	return err
}

// nextToCheck is the chapter with the fewest questions among those where some wait, or 0.
func nextToCheck(ctx context.Context) (int64, error) {
	ids, err := db.Select[int64](ctx, `select w.chapter_id from
			(select distinct q.chapter_id from questions q join question_packs p on p.id = q.pack_id
				where q.status = ? and p.hidden_at is null) w
		order by (select count(*) from questions q where q.chapter_id = w.chapter_id and q.type = ? and q.status = ?), w.chapter_id
		limit 1`, models.Draft, models.MCQ, models.Published)
	if err != nil {
		return 0, fmt.Errorf("find questions to check: %w", err)
	}
	if len(ids) == 0 {
		return 0, nil
	}

	return ids[0], nil
}

func checkChapter(ctx context.Context, client *ai.Client, chapterID int64) error {
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, chapterID)
	if err != nil {
		return err
	}
	level, err := LevelName(ctx, chapter.SubjectID)
	if err != nil {
		return err
	}
	questions, err := model.Query[models.Question]().
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		WhereEq("chapter_id", chapterID).WhereEq("status", models.Draft).WhereNotNull("pack_id").
		// In no order, so questions that the AI cannot answer do not hold up the rest.
		OrderByRaw("random()").Limit(checkSize).Get(ctx)
	if err != nil {
		return err
	}
	texts := make([]ai.QuestionText, len(questions))
	for i, q := range questions {
		texts[i].Stem = q.Stem
		for _, o := range q.Options {
			texts[i].Options = append(texts[i].Options, o.Text)
		}
	}
	solved, err := client.SolveMCQs(ctx, chapter.Subject.NameEn, level, chapter.BothNames(models.EnglishVersion), texts)
	if err != nil {
		return err
	}
	for i, q := range questions {
		answer, ok := solved[i]
		if !ok {
			continue
		}
		status, note := models.InReview, "The AI found no single right option."
		if answer >= 0 && answer < len(q.Options) {
			note = fmt.Sprintf("The AI chose another answer: %s", q.Options[answer].Text)
			if q.Options[answer].IsCorrect {
				status, note = models.Published, "The AI answered it without seeing the key and agreed."
			}
		}
		// Staff may have dealt with it meanwhile.
		_, err := db.Table("questions").WhereEq("id", q.ID).WhereEq("status", models.Draft).
			Update(ctx, db.Values{"status": status, "examiner_note": actions.Shorten(note, 500), "updated_at": date.Now(ctx)})
		if err != nil {
			return fmt.Errorf("save the check: %w", err)
		}
	}

	return nil
}
