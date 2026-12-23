package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addAIStartedAtToAnswers records when the AI began on a photo, a marking or a score, so a waiting student sees their
// place in the queue and the time left. The index finds the AI sets being made without reading every attempt.
func addAIStartedAtToAnswers(ctx context.Context) error {
	for _, table := range []string{"snaps", "cq_answers", "ielts_writings", "ielts_speakings"} {
		err := schema.Alter(ctx, table, func(table *schema.Blueprint) {
			table.Timestamp("ai_started_at").Nullable()
		})
		if err != nil {
			return err
		}
	}
	_, err := db.Exec(ctx, "create index attempts_ai_pending on attempts (created_at) where ai_status = 'pending'")

	return err
}
