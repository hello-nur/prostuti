package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// dropForSetsFromAIKeys removes the choice of what a student's own key may do: it now runs all AI on their account.
func dropForSetsFromAIKeys(ctx context.Context) error {
	return schema.Alter(ctx, "ai_keys", func(table *schema.Blueprint) {
		table.DropColumn("for_sets")
	})
}
