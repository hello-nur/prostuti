package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createChatAllowances holds the people for whom an admin decided about photos and files in chats, whatever the rule for
// everyone says. An empty limit follows their plan.
func createChatAllowances(ctx context.Context) error {
	return schema.Create(ctx, "chat_allowances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.Boolean("files")
		table.Integer("files_per_day").Nullable()
		table.Integer("file_mb").Nullable()
		table.Integer("file_hours").Nullable()
		table.ForeignID("set_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
