package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createMetricsDailyTable keeps one row of success measures for each Bangladesh day, filled by a nightly job, so the
// admin dashboard reads a few small rows instead of counting every answer.
func createMetricsDailyTable(ctx context.Context) error {
	return schema.Create(ctx, "metrics_daily", func(table *schema.Blueprint) {
		table.ID()
		table.Date("day").Unique()
		table.Integer("new_students").Default(0)
		// Cohort7 is the students who joined seven days before Day; Returned7 is how many of them were active on Day.
		table.Integer("cohort7").Default(0)
		table.Integer("returned7").Default(0)
		table.Integer("active_students").Default(0)
		// WeeklyActive is the students active on any of the seven days ending on Day; Streak7 is those active on all seven.
		table.Integer("weekly_active").Default(0)
		table.Integer("streak7").Default(0)
		table.Integer("answers").Default(0)
		table.Integer("strong_moves").Default(0)
		table.Integer("reports").Default(0)
		table.Integer("ai_calls").Default(0)
		table.BigInteger("ai_tokens").Default(0)
		table.Timestamps()
	})
}
