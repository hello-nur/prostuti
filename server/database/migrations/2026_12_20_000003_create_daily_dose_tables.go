package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createDailyDoseTables adds what keeps students coming back, shared by the website and the app: XP points for each
// action, the daily streak with its freezes, and each day's Daily Dose question set.
func createDailyDoseTables(ctx context.Context) error {
	err := schema.Create(ctx, "xp_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(20)
		table.Integer("points")
		// Ref names what earned the points, such as an answer or a day, so the same thing never pays twice.
		table.String("ref").Length(64)
		// Day is the Bangladesh date the points count for.
		table.Date("day")
		table.Timestamp("created_at").Nullable()

		table.Unique("user_id", "kind", "ref")
		table.Index("user_id", "day")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "streaks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.Integer("current").Default(0)
		table.Integer("best").Default(0)
		table.Date("last_active_on").Nullable()
		table.SmallInteger("freezes").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "daily_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Date("day")
		table.JSONB("question_ids")
		table.ForeignID("attempt_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "day")
	})
}
