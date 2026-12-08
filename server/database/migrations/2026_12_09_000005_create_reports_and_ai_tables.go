package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReportsAndAITables(ctx context.Context) error {
	err := schema.Create(ctx, "reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("reason").Length(30)
		table.Text("note").Nullable()
		table.String("status").Length(12).Default("open")
		table.ForeignID("resolved_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("question_id", "status")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "ai_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("purpose").Length(20)
		table.String("provider").Length(10)
		table.String("model").Length(60)
		table.Boolean("ok").Default(false)
		table.Integer("millis").Default(0)
		table.Text("error").Nullable()
		table.Timestamps()

		table.Index("created_at")
		table.Index("user_id", "purpose", "created_at")
	})
}
