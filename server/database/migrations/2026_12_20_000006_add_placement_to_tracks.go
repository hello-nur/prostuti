package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPlacementToTracks sets the size and time of each group's placement test, the optional test after sign-up.
func addPlacementToTracks(ctx context.Context) error {
	return schema.Alter(ctx, "tracks", func(table *schema.Blueprint) {
		table.SmallInteger("placement_count").Default(20)
		table.SmallInteger("placement_minutes").Default(10)
	})
}
