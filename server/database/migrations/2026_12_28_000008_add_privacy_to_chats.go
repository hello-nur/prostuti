package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addPrivacyToChats keeps when each person was last here and what they show and allow in chats. It also marks the
// messages whose writer was told that admins can read them, and keeps a ready-made message in its writer's language.
func addPrivacyToChats(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("last_seen_at").Nullable()
		table.Boolean("chat_presence").Default(true)
		table.Boolean("chat_receipts").Default(true)
		table.Boolean("chat_writes").Default(true)
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update users u set last_seen_at = s.last_seen_at from students s where s.user_id = u.id and s.last_seen_at is not null`); err != nil {
		return err
	}
	err = schema.Alter(ctx, "chat_messages", func(table *schema.Blueprint) {
		table.Boolean("staff_open").Default(false)
	})
	if err != nil {
		return err
	}

	// The admin panel is in English, and everyone else reads the site in Bangla until they choose.
	_, err = db.Exec(ctx, `update chat_messages m set body_bn = null, body = case
			when u.role in ('student', 'teacher') and coalesce(u.language, 'bn') = 'bn' then m.body_bn else m.body end
		from users u where u.id = m.user_id and m.kind = 'ready' and m.body_bn is not null`)

	return err
}
