package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUpazilasTable(ctx context.Context) error {
	return schema.Create(ctx, "upazilas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("district_id").Constrained().CascadeOnDelete()
		table.String("name_en").Length(100)
		table.String("name_bn").Length(100)
		table.String("slug").Length(100)
		table.Timestamps()

		table.Index("district_id")
		table.Index("slug")
		table.Unique("district_id", "slug")
	})
}
