package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAIBatchesTable(ctx context.Context) error {
	err := schema.Create(ctx, "ai_batches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("chapter_id").Constrained().CascadeOnDelete()
		table.Integer("count")
		table.Integer("difficulty")
		table.String("language").Length(2)
		table.String("status").Length(10).Default("queued")
		table.Integer("saved").Default(0)
		table.Text("error").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamp("seen_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "seen_at")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "ai_requests", func(table *schema.Blueprint) {
		table.DropColumn("bookmarked")
		table.ForeignID("ai_batch_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.ForeignID("ai_batch_id").Nullable().Constrained().NullOnDelete()
	})
}
