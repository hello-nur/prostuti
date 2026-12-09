package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBookmarksAndTutorTables(ctx context.Context) error {
	err := schema.Create(ctx, "bookmarks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.Text("note").Nullable()
		table.Timestamps()

		table.Unique("user_id", "question_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "tutor_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role").Length(10)
		table.Text("content")
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "attempts", func(table *schema.Blueprint) {
		table.String("ai_status").Length(10).Nullable()
		table.String("ai_error").Length(500).Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "ai_requests", func(table *schema.Blueprint) {
		table.Integer("tokens").Default(0)
	})
}
