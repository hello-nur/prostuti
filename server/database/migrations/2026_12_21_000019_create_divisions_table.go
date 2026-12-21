package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDivisionsTable(ctx context.Context) error {
	return schema.Create(ctx, "divisions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name_en").Length(100)
		table.String("name_bn").Length(100)
		table.String("slug").Length(100).Unique()
		table.Timestamps()

		table.Index("slug")
	})
}
