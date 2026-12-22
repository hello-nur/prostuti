package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addAIAnswersAndParentAccounts lets the AI tutor answer questions on the board, with a teacher able to check its
// answer, and marks accounts opened by a parent so they never have to pick a class.
func addAIAnswersAndParentAccounts(ctx context.Context) error {
	err := schema.Alter(ctx, "board_questions", func(table *schema.Blueprint) {
		// AIStatus is where the AI tutor's answer stands: waiting, answered, unsure or failed; null when it was not asked.
		table.String("ai_status").Length(20).Nullable()
		// AINote tells staff why the AI tutor did not answer.
		table.String("ai_note").Length(500).Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "board_answers", func(table *schema.Blueprint) {
		// An answer without a teacher is the AI tutor's.
		table.ForeignID("teacher_id").Nullable().Change()
		table.Boolean("by_ai").Default(false)
		table.ForeignID("checked_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("checked_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_parent").Default(false)
	})
}
