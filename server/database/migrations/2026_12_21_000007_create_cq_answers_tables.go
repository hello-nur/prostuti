package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createCQAnswersTables adds students' written answers to creative questions, each part marked by the AI and
// optionally changed by the student's teacher.
func createCQAnswersTables(ctx context.Context) error {
	err := schema.Create(ctx, "cq_answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		// Status is pending while the AI marks, then marked or failed.
		table.String("status").Length(10).Default("pending")
		table.String("error").Length(500).Nullable()
		table.Timestamp("marked_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "cq_answer_parts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cq_answer_id").Constrained().CascadeOnDelete()
		table.ForeignID("cq_part_id").Constrained().CascadeOnDelete()
		table.Text("answer").Nullable()
		// ImagePath is a photo of a handwritten answer, on the private disk.
		table.String("image_path").Length(300).Nullable()
		table.SmallInteger("ai_marks").Nullable()
		table.Text("read").Nullable()
		table.Text("missing").Nullable()
		table.Text("feedback").Nullable()
		table.SmallInteger("teacher_marks").Nullable()
		table.ForeignID("teacher_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("cq_answer_id", "cq_part_id")
	})
}
