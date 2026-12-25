package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createBattles adds live quiz battles: a few students answer the same questions at the same time. Students
// find each other in a list, which each of them can leave.
func createBattles(ctx context.Context) error {
	err := schema.Alter(ctx, "students", func(table *schema.Blueprint) {
		table.Boolean("listed").Default(true)
		table.Timestamp("last_seen_at").Nullable()

		table.Index("track", "last_seen_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "battles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("host_id").References("users").CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.JSONB("question_ids")
		// Version is the host's study version, which every player sees the questions in.
		table.String("version").Length(5)
		table.Integer("seconds")
		table.Integer("max_players")
		table.Boolean("friends_only").Default(false)
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()

		table.Index("host_id", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "battle_players", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("battle_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("status").Length(10)
		table.ForeignID("attempt_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()

		table.Unique("battle_id", "user_id")
		table.Index("user_id", "status")
	})
}
