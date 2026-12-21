package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUnionsTable(ctx context.Context) error {
	return schema.Create(ctx, "unions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("upazila_id").Constrained().CascadeOnDelete()
		table.String("name_en").Length(100)
		table.String("name_bn").Length(100)
		table.String("slug").Length(100)
		table.Timestamps()

		table.Index("upazila_id")
		table.Index("slug")
		table.Unique("upazila_id", "slug")
	})
}
