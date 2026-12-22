package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createQuestionPapersTable(ctx context.Context) error {
	return schema.Create(ctx, "question_papers", func(table *schema.Blueprint) {
		table.ID()
		table.String("source_key").Length(120).Unique()
		table.String("exam").Length(30)
		table.String("board").Length(40).Nullable()
		table.SmallInteger("year").Nullable()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.String("paper_code").Length(100).Nullable()
		table.Text("source_url")
		table.String("source_hash").Length(64)
		table.String("rights_basis").Length(30)
		table.Text("rights_reference")
		table.String("rights_status").Length(20)
		table.Timestamp("rights_verified_at").Nullable()
		table.Timestamps()

		table.Index("subject_id", "exam", "board", "year")
		table.Index("rights_status")
	})
}
