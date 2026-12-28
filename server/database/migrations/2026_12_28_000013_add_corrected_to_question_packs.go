package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCorrectedToQuestionPacks counts the questions of a pack whose text or answer a later file corrected.
func addCorrectedToQuestionPacks(ctx context.Context) error {
	return schema.Alter(ctx, "question_packs", func(table *schema.Blueprint) {
		table.Integer("corrected").Default(0)
	})
}
