package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSnapsTable adds "snap a question": a photo of a question from any book, explained step by step by the AI,
// with three similar questions.
func createSnapsTable(ctx context.Context) error {
	return schema.Create(ctx, "snaps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("image_path").Length(300)
		table.String("language").Length(2).Default("bn")
		// Status is pending while the AI works, then done or failed.
		table.String("status").Length(10).Default("pending")
		table.Text("read").Nullable()
		table.Text("steps").Nullable()
		table.Text("answer").Nullable()
		table.ForeignID("subject_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("chapter_id").Nullable().Constrained().NullOnDelete()
		// Similar holds three practice questions: from the bank when it has some on the topic, else AI-made and unreviewed.
		table.JSONB("similar").Nullable()
		table.String("error").Length(500).Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
}
