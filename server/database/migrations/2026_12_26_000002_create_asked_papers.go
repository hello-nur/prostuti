package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAskedPapers keeps which topics real board papers asked, as the AI noted them from pages on the web: the papers, the
// topics of each chapter, and which paper asked which. The papers' own questions are never saved. A question written on a
// topic points at it.
func createAskedPapers(ctx context.Context) error {
	err := schema.Create(ctx, "asked_papers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.String("exam").Length(10)
		table.String("board").Length(40)
		table.SmallInteger("year")
		table.String("status").Length(12).Default("queued")
		table.Text("url").Nullable()
		table.Text("title").Nullable()
		table.Text("error").Nullable()
		table.Timestamp("tried_at")
		table.Boolean("hidden").Default(false)
		table.Timestamps()

		table.Unique("subject_id", "exam", "board", "year")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "asked_topics", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chapter_id").Constrained().CascadeOnDelete()
		table.String("name").Length(150)
		table.Boolean("hidden").Default(false)
		table.Timestamps()

		table.Unique("chapter_id", "name")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "asked_paper_topics", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("asked_paper_id").Constrained().CascadeOnDelete()
		table.ForeignID("asked_topic_id").Constrained().CascadeOnDelete()

		table.Unique("asked_paper_id", "asked_topic_id")
		table.Index("asked_topic_id")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.ForeignID("asked_topic_id").Nullable().Constrained().NullOnDelete()
		table.Index("asked_topic_id")
	})
}
