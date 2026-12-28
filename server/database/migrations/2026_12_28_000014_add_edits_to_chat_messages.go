package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addEditsToChatMessages notes when a message was changed, and keeps its first words for staff who check chats.
func addEditsToChatMessages(ctx context.Context) error {
	return schema.Alter(ctx, "chat_messages", func(table *schema.Blueprint) {
		table.Timestamp("edited_at").Nullable()
		table.Text("first_body").Nullable()
	})
}
