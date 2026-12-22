package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPaperIDToQuestionSources(ctx context.Context) error {
	return schema.Alter(ctx, "question_sources", func(table *schema.Blueprint) {
		table.ForeignID("paper_id").Nullable().References("question_papers").NullOnDelete()
		table.String("paper_item").Length(40).Nullable()

		table.Unique("paper_id", "paper_item")
	})
}
