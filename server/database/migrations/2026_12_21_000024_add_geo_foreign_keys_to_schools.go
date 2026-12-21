package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGeoForeignKeysToSchools(ctx context.Context) error {
	err := schema.Alter(ctx, "schools", func(table *schema.Blueprint) {
		table.ForeignID("division_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("district_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("upazila_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("metro_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("union_id").Nullable().Constrained().NullOnDelete()

		table.Index("division_id")
		table.Index("district_id")
		table.Index("upazila_id")
		table.Index("metro_id")
		table.Index("union_id")
	})
	if err != nil {
		return err
	}

	return nil
}
