package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// indexAnswersByTime keeps the weekly boards fast: Home and the leaderboard read only one week of answers.
func indexAnswersByTime(ctx context.Context) error {
	return schema.Alter(ctx, "attempt_answers", func(table *schema.Blueprint) {
		table.Index("answered_at")
	})
}
