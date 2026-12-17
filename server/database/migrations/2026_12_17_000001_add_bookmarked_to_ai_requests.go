package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBookmarkedToAiRequests(ctx context.Context) error {
	return schema.Alter(ctx, "ai_requests", func(table *schema.Blueprint) {
		table.Boolean("bookmarked").Default(false)
	})
}
