package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createHelpAndSupportTables adds the help centre's articles and the support tickets students send with "Report a problem".
func createHelpAndSupportTables(ctx context.Context) error {
	err := schema.Create(ctx, "help_articles", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(100).Unique()
		table.String("category").Length(50)
		table.String("title_en").Length(200)
		table.String("title_bn").Length(200)
		table.Text("body_en")
		table.Text("body_bn")
		table.Boolean("published").Default(false)
		table.Integer("sort").Default(0)
		table.Timestamps()

		table.Index("published", "category", "sort")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "support_tickets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("category").Length(30)
		table.Text("message")
		// Page is the web address or app screen the student was on when they reported the problem.
		table.String("page").Length(500).Nullable()
		table.String("app_version").Length(50).Nullable()
		table.String("status").Length(10).Default("open")
		table.ForeignID("assigned_to").Nullable().References("users").NullOnDelete()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("user_id", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "support_ticket_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("support_ticket_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Boolean("from_staff").Default(false)
		table.Text("body")
		table.Timestamps()

		table.Index("support_ticket_id", "created_at")
	})
}
