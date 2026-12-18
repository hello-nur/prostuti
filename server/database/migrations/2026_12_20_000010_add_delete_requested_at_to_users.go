package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addDeleteRequestedAtToUsers marks accounts a student asked to delete; they go once the undo period has passed.
func addDeleteRequestedAtToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("delete_requested_at").Nullable()
		table.Index("delete_requested_at")
	})
}
