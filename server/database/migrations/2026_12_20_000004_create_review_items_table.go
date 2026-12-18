package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createReviewItemsTable adds spaced review: each question a student got wrong comes back after growing gaps of days.
func createReviewItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "review_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.SmallInteger("step").Default(1)
		table.Date("due_on")
		table.Timestamp("done_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "question_id")
		table.Index("user_id", "due_on")
	})
}
