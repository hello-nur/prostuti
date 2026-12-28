package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAnswerChecks keeps the questions staff had the AI check for a wrong answer, and what it changed, so it can be undone.
func createAnswerChecks(ctx context.Context) error {
	return schema.Create(ctx, "answer_checks", func(table *schema.Blueprint) {
		table.ID()
		// A question is checked once.
		table.ForeignID("question_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("result").Length(12).Default("waiting")
		// Tries counts the calls in which the AI left the question out.
		table.Integer("tries").Default(0)
		table.ForeignID("old_option_id").Nullable().References("question_options").NullOnDelete()
		table.ForeignID("new_option_id").Nullable().References("question_options").NullOnDelete()
		table.Text("old_explanation").Nullable()
		table.Timestamps()
		table.Index("result", "updated_at")
	})
}
