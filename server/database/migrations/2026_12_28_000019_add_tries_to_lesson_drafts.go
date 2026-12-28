package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addTriesToLessonDrafts counts how often the AI was too busy to write a chapter's lessons.
func addTriesToLessonDrafts(ctx context.Context) error {
	return schema.Alter(ctx, "lesson_drafts", func(table *schema.Blueprint) {
		table.Integer("tries").Default(0)
	})
}
