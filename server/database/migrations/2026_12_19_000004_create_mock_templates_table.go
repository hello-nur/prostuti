package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createMockTemplatesTable adds ready-made mock tests that copy a real paper's weights, such as the BCS preliminary.
func createMockTemplatesTable(ctx context.Context) error {
	return schema.Create(ctx, "mock_templates", func(table *schema.Blueprint) {
		table.ID()
		// Slug names templates the seeder adds, so later deploys find them instead of adding them again.
		table.String("slug").Length(80).Nullable().Unique()
		table.ForeignID("track_id").Nullable().Constrained().NullOnDelete()
		table.String("name_en").Length(150)
		table.String("name_bn").Length(150)
		table.SmallInteger("duration_minutes")
		table.Double("negative_mark").Default(0)
		// Distribution lists each subject and how many questions it gets, in the paper's order.
		table.JSONB("distribution")
		table.Boolean("active").Default(true)
		table.Integer("sort").Default(0)
		table.Timestamps()

		table.Index("track_id", "active")
	})
}
