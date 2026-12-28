package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPageVisits keeps which pages a student opened and roughly where from, for the days set in Student activity. It
// stays empty until an admin turns that on.
func createPageVisits(ctx context.Context) error {
	err := schema.Create(ctx, "page_visits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Page is the page's route name, or "app" for the Android app. It is null when only the area is kept.
		table.String("page").Length(40).Nullable()
		table.ForeignID("subject_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("chapter_id").Nullable().Constrained().NullOnDelete()
		// Area is a district or a division, never an address or a point on the map.
		table.String("area").Length(40).Nullable()
		table.Timestamp("visited_at")

		table.Index("user_id", "visited_at")
		table.Index("visited_at")
	})
	if err != nil {
		return err
	}

	return grant(ctx, "students.activity", "admin")
}
