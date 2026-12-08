package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttemptsTables(ctx context.Context) error {
	err := schema.Create(ctx, "attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("mode").Length(10)
		table.String("title")
		table.ForeignID("track_id").Nullable().Constrained().NullOnDelete()
		table.JSONB("settings")
		table.Integer("duration_seconds").Nullable()
		table.Double("negative_mark").Default(0)
		table.Timestamp("started_at")
		table.Timestamp("deadline_at").Nullable()
		table.Timestamp("submitted_at").Nullable()
		table.Integer("total").Default(0)
		table.Integer("correct").Default(0)
		table.Integer("wrong").Default(0)
		table.Double("score").Default(0)
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "attempt_answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("attempt_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.SmallInteger("position")
		table.ForeignID("option_id").Nullable().References("question_options").NullOnDelete()
		table.Boolean("is_correct").Nullable()
		table.Timestamp("answered_at").Nullable()

		table.Unique("attempt_id", "question_id")
		table.Index("attempt_id", "position")
	})
}
