package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addFocusToAIBatches keeps what kind of questions staff asked for, and the exam years to follow.
func addFocusToAIBatches(ctx context.Context) error {
	return schema.Alter(ctx, "ai_batches", func(table *schema.Blueprint) {
		table.String("focus").Length(12).Default("mixed")
		table.Integer("year_from").Nullable()
		table.Integer("year_to").Nullable()
	})
}
