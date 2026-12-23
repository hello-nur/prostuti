package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createStaffAlertReads remembers how much of each kind of waiting work a staff member has already seen, so the bell
// counts only what came after.
func createStaffAlertReads(ctx context.Context) error {
	return schema.Create(ctx, "staff_alert_reads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Alert is the alert's address in the panel, such as /admin/review.
		table.String("alert").Length(200)
		table.Integer("count")
		table.Timestamps()

		table.Unique("user_id", "alert")
	})
}
