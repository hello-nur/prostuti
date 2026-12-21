package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudentProfileChanges(ctx context.Context) error {
	return schema.Create(ctx, "student_profile_changes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("from_track").Length(40)
		table.SmallInteger("from_class_no").Nullable()
		table.String("to_track").Length(40)
		table.SmallInteger("to_class_no").Nullable()
		table.Text("reason")
		table.String("status").Length(12).Default("pending")
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Text("review_note").Nullable()
		table.Timestamp("reviewed_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "status")
		table.Index("status", "created_at")
	})
}
