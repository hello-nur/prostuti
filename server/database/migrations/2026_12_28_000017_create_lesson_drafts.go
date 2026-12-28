package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLessonDrafts keeps which chapters the AI is asked to write lessons for, and marks the texts it wrote until a
// person has checked them.
func createLessonDrafts(ctx context.Context) error {
	err := schema.Create(ctx, "lesson_drafts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chapter_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("status").Length(12).Default("queued")
		table.Text("error").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "chapter_readings", func(table *schema.Blueprint) {
		// by_ai is whether the AI wrote the text and nobody has saved it since.
		table.Boolean("by_ai").Default(false)
	})
}
