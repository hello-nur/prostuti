package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSearchPages keeps the titles, descriptions and opening words of the public pages, which admins edit.
func createSearchPages(ctx context.Context) error {
	return schema.Create(ctx, "search_pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(40).Unique()
		table.Text("title_bn")
		table.Text("title_en")
		table.Text("description_bn")
		table.Text("description_en")
		table.Text("intro_bn").Default("")
		table.Text("intro_en").Default("")
		// FileSum is the sum of the seeded texts, to tell a row nobody edited.
		table.String("file_sum").Length(64).Default("")
		table.Timestamp("updated_at").UseCurrent()
	})
}
