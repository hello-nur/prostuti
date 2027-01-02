package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPaperDrafts keeps the questions typed up from a past paper until its reuse rights are authorized.
func createPaperDrafts(ctx context.Context) error {
	return schema.Create(ctx, "paper_drafts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("paper_id").Unique().References("question_papers").CascadeOnDelete()
		table.JSONB("questions")
		table.Timestamps()
	})
}
