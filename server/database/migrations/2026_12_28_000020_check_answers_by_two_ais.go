package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// checkAnswersByTwoAIs has the answers checked again that one AI alone may have settled, because it could stand in for the
// second one. A changed answer goes back to what it was, and the questions wait in the review queue until two different AIs
// agree. Those a person dealt with stay as they are.
func checkAnswersByTwoAIs(ctx context.Context) error {
	const settled = `from answer_checks c where c.question_id = q.id and c.result in ('fixed', 'agreed') and q.reviewed_by is null and q.status = 'published'`
	for _, step := range []string{
		`update question_options o set is_correct = (o.id = c.old_option_id) from answer_checks c, questions q
			where q.id = o.question_id and c.question_id = q.id and c.result = 'fixed' and c.old_option_id is not null and q.reviewed_by is null and q.status = 'published'`,
		`update questions q set explanation = c.old_explanation ` + settled + ` and c.result = 'fixed' and c.old_option_id is not null`,
	} {
		if _, err := db.Exec(ctx, step); err != nil {
			return fmt.Errorf("take back answers one AI changed: %w", err)
		}
	}
	// The checks go back into the queue before their questions change status, which tells which ones these are.
	ids, err := db.Select[int64](ctx, `update answer_checks c set result = 'waiting', tries = 0, old_option_id = null, new_option_id = null, old_explanation = null, updated_at = now() at time zone 'utc'
		from questions q where c.question_id = q.id and c.result in ('fixed', 'agreed') and q.reviewed_by is null and q.status = 'published' returning q.id`)
	if err != nil {
		return fmt.Errorf("queue answers again: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	_, err = db.Exec(ctx, `update questions set status = 'review', examiner_note = 'One AI alone may have checked this answer, so two check it again.', updated_at = now() at time zone 'utc'
		where id = any(?)`, ids)
	if err != nil {
		return fmt.Errorf("send questions back to review: %w", err)
	}

	return nil
}
