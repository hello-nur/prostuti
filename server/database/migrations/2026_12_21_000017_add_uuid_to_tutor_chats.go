package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addUUIDToTutorChats gives each tutor chat a random id for its links, so a chat's address cannot be guessed from
// another one's, as /tutor?chat=3 could.
func addUUIDToTutorChats(ctx context.Context) error {
	err := schema.Alter(ctx, "tutor_chats", func(table *schema.Blueprint) {
		table.String("uuid").Length(36).Nullable()
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "update tutor_chats set uuid = gen_random_uuid()::text where uuid is null"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "alter table tutor_chats alter column uuid set not null"); err != nil {
		return err
	}

	return schema.Alter(ctx, "tutor_chats", func(table *schema.Blueprint) {
		table.Unique("uuid")
	})
}
