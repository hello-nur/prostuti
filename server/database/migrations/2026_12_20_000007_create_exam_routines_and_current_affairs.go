package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createExamRoutinesAndCurrentAffairs adds each group's exam timetable, shown as a countdown, and marks the monthly
// current affairs topics of the job-exam subjects.
func createExamRoutinesAndCurrentAffairs(ctx context.Context) error {
	err := schema.Create(ctx, "exam_routines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("track_id").Constrained().CascadeOnDelete()
		table.String("paper_name_en").Length(150)
		table.String("paper_name_bn").Length(150)
		table.Timestamp("starts_at")
		table.String("link").Length(500).Nullable()
		table.Timestamps()

		table.Index("track_id", "starts_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "topics", func(table *schema.Blueprint) {
		// Month is set on a current affairs topic: the first day of the month it covers.
		table.Date("month").Nullable()
	})
}
