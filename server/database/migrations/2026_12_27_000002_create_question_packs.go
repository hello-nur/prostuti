package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createQuestionPacks keeps the collections of questions that others made and we may use. A question remembers its pack, so
// a whole pack is credited, counted and hidden together.
func createQuestionPacks(ctx context.Context) error {
	err := schema.Create(ctx, "question_packs", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(40).Unique()
		table.String("title").Length(120)
		table.Text("credit")
		table.Text("url")
		table.String("status").Length(12).Default("queued")
		table.Integer("total").Default(0)
		table.Integer("read").Default(0)
		table.Integer("added").Default(0)
		table.Integer("repeats").Default(0)
		table.Integer("unfit").Default(0)
		table.Text("error").Nullable()
		table.Timestamp("hidden_at").Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.ForeignID("pack_id").Nullable().References("question_packs").NullOnDelete()
		// Set while a question is hidden only because its pack is.
		table.Boolean("hidden_with_pack").Default(false)
		table.Index("pack_id", "status")
	})
}
