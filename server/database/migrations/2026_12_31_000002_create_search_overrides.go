package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSearchOverrides keeps the pages with search words of their own and those hidden from search engines.
func createSearchOverrides(ctx context.Context) error {
	return schema.Create(ctx, "search_overrides", func(table *schema.Blueprint) {
		table.ID()
		table.String("path").Length(200).Unique()
		table.Text("title_bn").Default("")
		table.Text("title_en").Default("")
		table.Text("description_bn").Default("")
		table.Text("description_en").Default("")
		table.Boolean("hidden").Default(false)
		table.Timestamp("updated_at").UseCurrent()
	})
}
