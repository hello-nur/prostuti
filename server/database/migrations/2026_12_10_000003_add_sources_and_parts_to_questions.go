package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSourcesAndPartsToQuestions(ctx context.Context) error {
	err := schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.String("image_path").Nullable()
		table.String("stats_flag").Length(12).Nullable()

		table.Index("type", "status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "question_sources", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.String("exam").Length(30)
		table.String("board").Length(40).Nullable()
		table.SmallInteger("year").Nullable()
		table.String("institution").Length(150).Nullable()
		table.String("unit").Length(40).Nullable()

		table.Index("question_id")
		table.Index("board", "year")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "cq_parts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.SmallInteger("part")
		table.Text("prompt")
		table.Text("model_answer").Nullable()
		table.SmallInteger("marks")

		table.Unique("question_id", "part")
	})
}
