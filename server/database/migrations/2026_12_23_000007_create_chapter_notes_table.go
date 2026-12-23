package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createChapterNotesTable keeps what the AI noted down from a chapter's pages of the textbook. Questions are written from
// these notes; students never see them.
func createChapterNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "chapter_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chapter_id").Unique().Constrained().CascadeOnDelete()
		table.String("book_url").Length(500)
		table.Integer("from_page")
		table.Integer("to_page")
		// read_to is the last page read, so a reading that was cut off goes on from there.
		table.Integer("read_to")
		table.Text("body")
		table.String("status").Length(12).Default("queued")
		table.Text("error").Nullable()
		table.Timestamps()
	})
}
