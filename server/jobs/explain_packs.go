package jobs

import (
	"context"
	"errors"
	"fmt"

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

// ExplainPacks has the AI explain questions of packs that came without an explanation, those students got wrong first. The
// AI solves each one without its key: where it agrees, its reason is saved, and otherwise a reviewer gets the question.
type ExplainPacks struct{}

func (ExplainPacks) JobName() string { return "questions.explain-packs" }

func (ExplainPacks) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: checkTimeout}
}

// QueuePackExplanations is the scheduled task: it starts the explaining while a question students missed has none.
func QueuePackExplanations(ctx context.Context) error {
	client, err := services.AI(ctx)
	if err != nil || !client.Can(ai.PartExplain) {
		return err
	}
	if first, err := actions.AnswersFirst(ctx); err != nil || first {
		return err
	}
	chapter, err := nextToExplain(ctx)
	if err != nil || chapter == 0 {
		return err
	}
	_, err = queue.Dispatch(ctx, ExplainPacks{})

	return err
}

func (ExplainPacks) Handle(ctx context.Context) error {
	_, err := cache.Lock("questions.explain-packs", checkTimeout).Run(ctx, func(ctx context.Context) error {
		client, err := services.AI(ctx)
		if err != nil || !client.Can(ai.PartExplain) {
			return err
		}
		cfg, err := settings.Get(ctx)
		if err != nil {
			return err
		}
		chapter, err := nextToExplain(ctx)
		if err != nil || chapter == 0 {
			return err
		}
		if over, err := actions.PoolOverBudget(ctx, client, cfg.Pool, ai.PartExplain); err != nil || over {
			return err
		}
		if spent, err := actions.ExplainDaySpent(ctx, client, cfg.Pool); err != nil || spent {
			return err
		}
		if err := actions.PartTurn(ctx, client, cfg.Pool, ai.PartExplain); err != nil {
			if errors.Is(err, actions.ErrPoolDay) {
				return nil
			}
			return err
		}

		return explainChapter(ctx, client, chapter)
	})

	return err
}

// missed are the published questions of packs that students got wrong and that explain nothing.
func missed() *model.Builder[models.Question] {
	return model.Query[models.Question]().WhereEq("status", models.Published).WhereEq("type", models.MCQ).WhereNotNull("pack_id").
		WhereRaw("coalesce(explanation, '') = '' and answered_count > correct_count")
}

// nextToExplain is the chapter of the question most students got wrong, or 0.
func nextToExplain(ctx context.Context) (int64, error) {
	ids, err := missed().OrderByRaw("answered_count - correct_count desc, id").Limit(1).Pluck[int64](ctx, "chapter_id")
	if err != nil {
		return 0, fmt.Errorf("find questions to explain: %w", err)
	}
	if len(ids) == 0 {
		return 0, nil
	}

	return ids[0], nil
}

func explainChapter(ctx context.Context, client *ai.Client, chapterID int64) error {
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, chapterID)
	if err != nil {
		return err
	}
	level, err := LevelName(ctx, chapter.SubjectID)
	if err != nil {
		return err
	}
	questions, err := missed().
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		WhereEq("chapter_id", chapterID).OrderByRaw("answered_count - correct_count desc, id").Limit(checkSize).Get(ctx)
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
	solved, err := client.ExplainMCQs(ctx, chapter.Subject.NameEn, level, chapter.BothNames(models.EnglishVersion), texts)
	if err != nil {
		return err
	}
	for i, q := range questions {
		answer, ok := solved[i]
		if !ok {
			continue
		}
		values := db.Values{"status": models.InReview, "examiner_note": "Students got it wrong, and the AI found no single right option."}
		if answer.Correct >= 0 && answer.Correct < len(q.Options) {
			if q.Options[answer.Correct].IsCorrect {
				if answer.Reason == "" {
					continue
				}
				values = db.Values{"explanation": answer.Reason}
			} else {
				values["examiner_note"] = actions.Shorten(fmt.Sprintf("Students got it wrong, and the AI chose another answer: %s. %s", q.Options[answer.Correct].Text, answer.Reason), 500)
			}
		}
		values["updated_at"] = date.Now(ctx)
		// Staff may have dealt with it meanwhile.
		_, err := db.Table("questions").WhereEq("id", q.ID).WhereEq("status", models.Published).WhereRaw("coalesce(explanation, '') = ''").Update(ctx, values)
		if err != nil {
			return fmt.Errorf("save the explanation: %w", err)
		}
	}

	return nil
}
