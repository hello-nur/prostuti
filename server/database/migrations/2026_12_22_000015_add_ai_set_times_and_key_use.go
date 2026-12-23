package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addAISetTimesAndKeyUse records when the AI began and finished an AI set, for the time a waiting student is told, and
// whether a student's own key may also write their sets. Keys saved before were promised to the tutor only, so theirs stay off.
func addAISetTimesAndKeyUse(ctx context.Context) error {
	err := schema.Alter(ctx, "attempts", func(table *schema.Blueprint) {
		table.Timestamp("ai_started_at").Nullable()
		table.Timestamp("ai_ready_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "ai_keys", func(table *schema.Blueprint) {
		table.Boolean("for_sets").Default(false)
	})
}
