package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addTypeToAIBatches tells multiple-choice batches from creative-question ones, which chapter question pools ask for apart.
func addTypeToAIBatches(ctx context.Context) error {
	return schema.Alter(ctx, "ai_batches", func(table *schema.Blueprint) {
		table.String("type").Length(12).Default("mcq")
		table.Index("chapter_id", "type")
	})
}
