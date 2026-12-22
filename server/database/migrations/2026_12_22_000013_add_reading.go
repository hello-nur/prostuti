package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addReading keeps each chapter's reading text, one for each version, and the address of each subject's textbook.
func addReading(ctx context.Context) error {
	err := schema.Alter(ctx, "subjects", func(table *schema.Blueprint) {
		table.String("book_bn").Length(500).Nullable()
		table.String("book_en").Length(500).Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "chapter_readings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chapter_id").Constrained().CascadeOnDelete()
		table.String("version").Length(2)
		table.Text("body")
		table.Boolean("published").Default(false)
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Unique("chapter_id", "version")
	})
}
