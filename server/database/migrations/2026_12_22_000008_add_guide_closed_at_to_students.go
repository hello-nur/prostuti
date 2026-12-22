package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addGuideClosedAtToStudents remembers which students closed the checklist that Home shows to new students.
func addGuideClosedAtToStudents(ctx context.Context) error {
	return schema.Alter(ctx, "students", func(table *schema.Blueprint) {
		table.Timestamp("guide_closed_at").Nullable()
	})
}
