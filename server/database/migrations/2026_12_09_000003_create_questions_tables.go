package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createQuestionsTables(ctx context.Context) error {
	err := schema.Create(ctx, "questions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("chapter_id").Constrained().CascadeOnDelete()
		table.ForeignID("topic_id").Nullable().Constrained().NullOnDelete()
		table.String("type").Length(10).Default("mcq")
		table.Text("stem")
		table.Text("explanation").Nullable()
		table.SmallInteger("difficulty").Default(3)
		table.String("language").Length(2).Default("bn")
		table.String("status").Length(12).Default("review")
		table.String("origin").Length(12).Default("manual")
		table.String("source_note").Nullable()
		table.String("examiner_note").Length(500).Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Integer("report_count").Default(0)
		table.Integer("answered_count").Default(0)
		table.Integer("correct_count").Default(0)
		table.Timestamps()

		table.Index("chapter_id", "status")
		table.Index("status", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "question_options", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.SmallInteger("position")
		table.Text("text")
		table.Boolean("is_correct").Default(false)

		table.Unique("question_id", "position")
	})
}
