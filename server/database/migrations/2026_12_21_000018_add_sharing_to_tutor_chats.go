package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSharingToTutorChats lets a student share a tutor chat with friends through a link. The link has its own random
// token, apart from the chat's uuid, so the student can stop sharing and the old link stops working.
func addSharingToTutorChats(ctx context.Context) error {
	return schema.Alter(ctx, "tutor_chats", func(table *schema.Blueprint) {
		table.String("share_token").Length(36).Nullable()
		table.Timestamp("shared_at").Nullable()

		table.Unique("share_token")
	})
}
