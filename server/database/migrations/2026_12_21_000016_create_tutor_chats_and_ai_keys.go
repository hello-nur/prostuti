package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createTutorChatsAndAIKeys splits the tutor into chats by subject or topic, lets students bookmark chats and answers,
// and stores the student's own Groq or Gemini key, encrypted.
func createTutorChatsAndAIKeys(ctx context.Context) error {
	err := schema.Create(ctx, "ai_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("groq_key").Nullable()
		table.Text("gemini_key").Nullable()
		table.Timestamps()

		table.Unique("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "tutor_chats", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("subject").Length(60).Nullable()
		table.String("topic").Length(120).Nullable()
		table.String("title").Length(120)
		table.Boolean("bookmarked").Default(false)
		table.Timestamps()

		table.Index("user_id", "updated_at")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "tutor_messages", func(table *schema.Blueprint) {
		table.ForeignID("chat_id").Nullable().References("tutor_chats").CascadeOnDelete()
		table.Boolean("bookmarked").Default(false)

		table.Index("chat_id", "id")
	})
	if err != nil {
		return err
	}

	// Each student's single chat from before becomes their first chat.
	_, err = db.Exec(ctx, `insert into tutor_chats (user_id, title, created_at, updated_at)
		select user_id, 'Earlier chat', min(created_at), max(created_at) from tutor_messages group by user_id`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update tutor_messages set chat_id = (select c.id from tutor_chats c where c.user_id = tutor_messages.user_id)
		where chat_id is null`)

	return err
}
