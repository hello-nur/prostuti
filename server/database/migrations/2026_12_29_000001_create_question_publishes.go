package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createQuestionPublishes keeps every time staff published all questions of a filter at once, and which questions, so the
// worker can do it in steps and it can be undone.
func createQuestionPublishes(ctx context.Context) error {
	err := schema.Create(ctx, "question_publishes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		// The questions had this status before, and get it again when it is undone.
		table.String("from_status").Length(20)
		table.String("status").Length(12)
		table.Integer("total")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "question_publish_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_publish_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		// waiting, published, skipped or undone
		table.String("status").Length(12)
		table.Index("question_publish_id", "status")
		table.Index("question_id")
	})
}
