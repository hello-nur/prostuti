package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addHiddenWithPaperToQuestions(ctx context.Context) error {
	return schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.Boolean("hidden_with_paper").Default(false)
	})
}
