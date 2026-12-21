package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDistrictsTable(ctx context.Context) error {
	return schema.Create(ctx, "districts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("division_id").Constrained().CascadeOnDelete()
		table.String("name_en").Length(100)
		table.String("name_bn").Length(100)
		table.String("slug").Length(100)
		table.Timestamps()

		table.Index("division_id")
		table.Index("slug")
		table.Unique("division_id", "slug")
	})
}
