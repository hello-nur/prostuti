// Package adminanswerchecks lets staff send a number of questions to the AI, which fixes wrong answers, and take a fix back.
package adminanswerchecks

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/jobs"
	"app/models"
	"app/services"
)

// shown is how many fixes the page lists.
const shown = 100

type Filters struct {
	SubjectID int64 `json:"subject_id"`
}

type subject struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

// fix is one answer the AI changed.
type fix struct {
	ID         int64              `json:"id" db:"id"`
	QuestionID int64              `json:"question_id" db:"question_id"`
	Result     models.CheckResult `json:"result" db:"result"`
	Subject    string             `json:"subject_name" db:"subject_name"`
	Stem       string             `json:"stem" db:"stem"`
	Old        *string            `json:"old" db:"old"`
	New        *string            `json:"new" db:"new"`
	// Now is the answer the question has today, which a person may have changed since.
	Now         *string   `json:"now" db:"now"`
	Live        bool      `json:"live" db:"live"`
	Explanation *string   `json:"explanation" db:"explanation"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

func Index(r *web.Request) *web.Response {
	if err := actions.PublishesEverywhere(r); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/AnswerChecks", inertia.Props{
		"filters": filters, "configured": client.Can(ai.PartFixFirst, ai.PartFixSecond),
		"subjects": inertia.Lazy(subjects),
		"groups": inertia.Lazy(func(ctx context.Context) (map[string]int, error) {
			return actions.AnswersToCheck(ctx, filters.SubjectID)
		}),
		"queue": inertia.Lazy(func(ctx context.Context) (*actions.AnswerQueue, error) {
			return actions.AnswerQueueNow(ctx, client.Can(ai.PartFixFirst, ai.PartFixSecond))
		}),
		"counts": inertia.Lazy(counts), "checks": inertia.Lazy(fixes),
	})
}

func subjects(ctx context.Context) ([]subject, error) {
	return db.Select[subject](ctx, `select s.id, s.name_en as name from subjects s
		where exists (select 1 from questions q where q.subject_id = s.id and q.pack_id is not null) order by s.name_en, s.id`)
}

func counts(ctx context.Context) (map[models.CheckResult]int, error) {
	rows, err := db.Select[struct {
		Result models.CheckResult `db:"result"`
		N      int                `db:"n"`
	}](ctx, "select result, cast(count(*) as integer) as n from answer_checks group by result")
	counts := map[models.CheckResult]int{}
	for _, row := range rows {
		counts[row.Result] = row.N
	}

	return counts, err
}

func fixes(ctx context.Context) ([]fix, error) {
	return db.Select[fix](ctx, `select c.id, c.question_id, c.result, s.name_en as subject_name, q.stem, old.text as old, new.text as new, q.explanation, q.status = 'published' as live,
			(select min(o.text) from question_options o where o.question_id = q.id and o.is_correct) as now, c.updated_at
		from answer_checks c join questions q on q.id = c.question_id join subjects s on s.id = q.subject_id
			left join question_options old on old.id = c.old_option_id left join question_options new on new.id = c.new_option_id
		where c.result in (?, ?) order by c.updated_at desc, c.id desc limit ?`, models.CheckFixed, models.CheckUndone, shown)
}

type Batch struct {
	Group     string `json:"group"`
	Count     int    `json:"count"`
	SubjectID int64  `json:"subject_id"`
}

func (f *Batch) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Group, rule.Required, rule.In(actions.AnswerGroups...)), rule.Field(&f.Count, rule.Required, rule.In(50, 100)))
}

// Store sends questions to the AI's queue.
func Store(r *web.Request) *web.Response {
	if err := actions.PublishesEverywhere(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Batch]()
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	if !client.Can(ai.PartFixFirst, ai.PartFixSecond) {
		return web.Invalid("count", "Add a Groq or Gemini key in Settings first.")
	}
	queued, err := actions.QueueAnswerChecks(r, models.CurrentUser(r).ID, form.Group, form.SubjectID, form.Count)
	if err != nil {
		return web.Fail(err)
	}
	if queued == 0 {
		return web.Invalid("count", "No question of this kind is left to check.")
	}
	if err := jobs.StartAnswerChecks(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "questions.answers_checked", "", 0, map[string]any{"group": form.Group, "questions": queued}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d questions are in the queue. This page shows what the AI finds.", queued))

	return web.Back()
}

// Update has the worker go on with the queue now instead of at the next try.
func Update(r *web.Request) *web.Response {
	if err := actions.PublishesEverywhere(r); err != nil {
		return web.Fail(err)
	}
	waiting, err := actions.AnswersWait(r)
	if err != nil {
		return web.Fail(err)
	}
	if !waiting {
		inertia.Flash(r, "toast", "No question waits in the queue.")
		return web.Back()
	}
	if err := jobs.StartAnswerChecks(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The AI tries again now. This page shows how it goes.")

	return web.Back()
}

// Destroy takes a fix back.
func Destroy(r *web.Request) *web.Response {
	if err := actions.PublishesEverywhere(r); err != nil {
		return web.Fail(err)
	}
	check, err := model.FromRoute[models.AnswerCheck](r, "answer_check")
	if err != nil {
		return web.Fail(err)
	}
	err = actions.UndoAnswerFix(r, check, models.CurrentUser(r).ID)
	if errors.Is(err, actions.ErrNotFixed) {
		inertia.Flash(r, "toast", "This question has no fix to undo.")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "questions.answer_fix_undone", "question", check.QuestionID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The question has its old answer again.")

	return web.Back()
}
