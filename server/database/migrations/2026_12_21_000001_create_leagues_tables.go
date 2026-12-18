package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLeaguesTables adds weekly leagues: about thirty students of one group and tier race for XP from Saturday to Friday.
func createLeaguesTables(ctx context.Context) error {
	err := schema.Create(ctx, "leagues", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("tier").Default(0)
		table.Date("week_start")
		table.String("level").Length(50)
		table.String("track").Length(80)
		table.Timestamps()

		table.Index("week_start", "level", "track", "tier")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "league_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("league_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Date("week_start")
		table.Integer("tier").Default(0)
		// XPWeek, Rank and Outcome (up, down or stay) are written when the week closes.
		table.Integer("xp_week").Default(0)
		table.Integer("rank").Nullable()
		table.String("outcome").Length(10).Nullable()
		table.Timestamps()

		table.Unique("user_id", "week_start")
		table.Index("league_id")
	})
}
