package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addExplainedToQuestionPacks counts the questions of a pack that got their explanation from a later file.
func addExplainedToQuestionPacks(ctx context.Context) error {
	return schema.Alter(ctx, "question_packs", func(table *schema.Blueprint) {
		table.Integer("explained").Default(0)
	})
}
