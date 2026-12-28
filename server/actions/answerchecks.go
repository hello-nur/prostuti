package actions

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/permissions"
)

// PublishesEverywhere stops staff who publish in some subjects only.
func PublishesEverywhere(r *web.Request) error {
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return err
	}
	if _, everywhere := access.Scopes(permissions.QuestionsPublish); !everywhere {
		return web.Errorf(http.StatusForbidden, "This page needs the right to publish in every subject.")
	}

	return nil
}

// The groups of questions staff can have checked.
const (
	// DoubtfulAnswers wait in the review queue.
	DoubtfulAnswers = "doubtful"
	// MissedAnswers are the ones students got wrong, the most missed first.
	MissedAnswers = "missed"
	// UncheckedAnswers are with students and no AI or reviewer looked at them, the most answered first.
	UncheckedAnswers = "unchecked"
)

// AnswerGroups are the groups in the order the page shows them.
var AnswerGroups = []string{DoubtfulAnswers, MissedAnswers, UncheckedAnswers}

// toCheck are the questions of a group: multiple-choice ones of packs that no person reviewed and that were not checked here.
func toCheck(group string, subjectID int64) *model.Builder[models.Question] {
	q := model.Query[models.Question]().WhereEq("type", models.MCQ).WhereNull("reviewed_by").WhereNull("merged_into").WhereNull("image_path").
		WhereRaw("exists (select 1 from question_packs p where p.id = questions.pack_id and p.hidden_at is null)").
		WhereRaw("not exists (select 1 from answer_checks c where c.question_id = questions.id)")
	if subjectID != 0 {
		q = q.WhereEq("subject_id", subjectID)
	}
	switch group {
	case DoubtfulAnswers:
		return q.WhereEq("status", models.InReview).OrderByRaw("answered_count desc, id")
	case MissedAnswers:
		return q.WhereEq("status", models.Published).WhereRaw("answered_count > correct_count").OrderByRaw("answered_count - correct_count desc, id")
	default:
		return q.WhereEq("status", models.Published).WhereNull("examiner_note").OrderByRaw("answered_count desc, id")
	}
}

// AnswersToCheck counts the questions of each group.
func AnswersToCheck(ctx context.Context, subjectID int64) (map[string]int, error) {
	counts := map[string]int{}
	for _, group := range AnswerGroups {
		n, err := toCheck(group, subjectID).Count(ctx)
		if err != nil {
			return nil, fmt.Errorf("count the answers to check: %w", err)
		}
		counts[group] = int(n)
	}

	return counts, nil
}

// QueueAnswerChecks puts up to count questions of a group in the queue for the AI and reports how many.
func QueueAnswerChecks(ctx context.Context, userID int64, group string, subjectID int64, count int) (int, error) {
	ids, err := toCheck(group, subjectID).Limit(count).Pluck[int64](ctx, "id")
	if err != nil {
		return 0, fmt.Errorf("find answers to check: %w", err)
	}
	queued := 0
	for _, id := range ids {
		added, err := db.Table("answer_checks").InsertOrIgnore(ctx, db.Values{
			"question_id": id, "user_id": userID, "result": models.CheckWaiting, "created_at": date.Now(ctx), "updated_at": date.Now(ctx),
		})
		if err != nil {
			return queued, fmt.Errorf("queue an answer check: %w", err)
		}
		queued += int(added)
	}

	return queued, nil
}

// Verdict is what the AI made of a question's answer. Option is the right one's place when the result is agreed or fixed.
type Verdict struct {
	Result models.CheckResult
	Option int
	Reason string
	// Note tells reviewers how the AI came to it.
	Note string
}

// SettleAnswerCheck saves a verdict on a question loaded with its options. An agreed question goes to students, a fixed one with
// its new answer and reason, and one the AI is unsure of to the reviewers. A question staff dealt with meanwhile stays as it is.
func SettleAnswerCheck(ctx context.Context, check models.AnswerCheck, q models.Question, v Verdict) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		values := db.Values{"status": models.Published, "examiner_note": Shorten(v.Note, 500), "updated_at": date.Now(ctx)}
		result := db.Values{"result": v.Result}
		switch v.Result {
		case models.CheckUnsure:
			values["status"] = models.InReview
		case models.CheckFixed:
			values["explanation"] = optional(v.Reason)
			result["new_option_id"], result["old_explanation"] = q.Options[v.Option].ID, q.Explanation
			for _, o := range q.Options {
				if o.IsCorrect {
					result["old_option_id"] = o.ID
				}
			}
		}
		changed, err := db.Table("questions").WhereEq("id", q.ID).WhereEq("status", q.Status).WhereEq("stem", q.Stem).WhereNull("reviewed_by").Update(ctx, values)
		if err != nil {
			return fmt.Errorf("save the answer check: %w", err)
		}
		if changed == 0 {
			_, err := db.Table("answer_checks").WhereEq("id", check.ID).Delete(ctx)
			return err
		}
		if v.Result == models.CheckFixed {
			if err := markRight(ctx, q.ID, q.Options[v.Option].ID); err != nil {
				return err
			}
		}

		return model.Update(ctx, &check, result)
	})
}

// ErrNotFixed means there is no fix to undo.
var ErrNotFixed = errors.New("this question has no fix to undo")

// UndoAnswerFix gives a question the answer and explanation it had before the AI's fix. The person who decides that has
// reviewed it, so neither the AI nor a later pack file changes it again.
func UndoAnswerFix(ctx context.Context, check models.AnswerCheck, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		undone, err := db.Table("answer_checks").WhereEq("id", check.ID).WhereEq("result", models.CheckFixed).WhereNotNull("old_option_id").
			Update(ctx, db.Values{"result": models.CheckUndone, "updated_at": date.Now(ctx)})
		if err != nil {
			return fmt.Errorf("undo a fix: %w", err)
		}
		if undone == 0 {
			return ErrNotFixed
		}
		_, err = db.Table("questions").WhereEq("id", check.QuestionID).Update(ctx, db.Values{
			"explanation": check.OldExplanation, "examiner_note": "Staff took back the AI's change of the answer.",
			"reviewed_by": userID, "reviewed_at": date.Now(ctx), "updated_at": date.Now(ctx),
		})
		if err != nil {
			return fmt.Errorf("undo a fix: %w", err)
		}

		return markRight(ctx, check.QuestionID, *check.OldOptionID)
	})
}

// markRight makes one option of a question its only right one.
func markRight(ctx context.Context, questionID, optionID int64) error {
	_, err := db.Table("question_options").WhereEq("question_id", questionID).Update(ctx, db.Values{"is_correct": db.Raw("id = ?", optionID)})
	if err != nil {
		return fmt.Errorf("change the right option: %w", err)
	}

	return nil
}
