package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTeacherPapers adds the question papers that teachers make from the question bank and print for their class.
func createTeacherPapers(ctx context.Context) error {
	return schema.Create(ctx, "teacher_papers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("teacher_id").References("users").CascadeOnDelete()
		table.ForeignID("level_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.String("school").Length(150)
		table.String("title").Length(150)
		// ChapterIDs is empty for the whole book.
		table.JSONB("chapter_ids")
		table.JSONB("question_ids")
		// Version is the language the paper is printed in.
		table.String("version").Length(5)
		table.Integer("minutes")
		table.Timestamps()

		table.Index("teacher_id")
	})
}
