package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createChats adds private chats between two people: friends, a teacher and a student of their class, or two staff.
func createChats(ctx context.Context) error {
	err := schema.Create(ctx, "chats", func(table *schema.Blueprint) {
		table.ID()
		table.String("kind").Length(10)
		// LowID is the smaller user id of the two, so each pair has one chat of a kind.
		table.ForeignID("low_id").References("users").CascadeOnDelete()
		table.ForeignID("high_id").References("users").CascadeOnDelete()
		table.Timestamp("last_at").Nullable()
		table.Timestamps()

		table.Unique("low_id", "high_id", "kind")
		table.Index("high_id")
		table.Index("kind", "last_at")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "chat_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chat_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// ReadID is the last message this person has seen.
		table.BigInteger("read_id").Default(0)
		table.Boolean("muted").Default(false)
		table.Timestamp("blocked_at").Nullable()
		table.Timestamps()

		table.Unique("chat_id", "user_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "chat_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chat_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Kind is text (typed), ready (a ready-made message) or file.
		table.String("kind").Length(10)
		table.String("body").Length(1000)
		table.String("body_bn").Length(1000).Nullable()
		table.Timestamp("hidden_at").Nullable()
		table.Timestamp("checked_at").Nullable()
		table.Boolean("worry").Default(false)
		table.Timestamp("deleted_at").Nullable()
		// ExpiresAt is when the message is deleted for good, for those whose plan keeps messages for some days only.
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Index("chat_id", "id")
		table.Index("user_id", "created_at")
		table.Index("expires_at")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "chat_files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chat_message_id").Unique().Constrained().CascadeOnDelete()
		table.String("name").Length(150)
		table.String("mime").Length(100)
		table.Integer("size")
		table.Integer("width").Default(0)
		table.Integer("height").Default(0)
		table.String("path").Unique()
		table.Timestamp("expires_at")
		// PurgedAt is when the bytes were deleted.
		table.Timestamp("purged_at").Nullable()
		table.Timestamps()

		table.Index("purged_at", "expires_at")
	})
	if err != nil {
		return err
	}
	// PremiumUntil gives an account the premium limits until that moment.
	err = schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("premium_until").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "chat_message_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chat_message_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("reason").Length(300).Nullable()
		table.Timestamps()

		table.Unique("chat_message_id", "user_id")
	})
	if err != nil {
		return err
	}
	if err := grant(ctx, "chats.answer", "admin"); err != nil {
		return err
	}

	return grant(ctx, "chats.check", "admin")
}
