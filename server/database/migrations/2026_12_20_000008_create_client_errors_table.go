package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createClientErrorsTable keeps the app's crashes and JavaScript errors so staff can see what breaks on phones.
func createClientErrorsTable(ctx context.Context) error {
	return schema.Create(ctx, "client_errors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		// Kind is "js" for a JavaScript error or "crash" for an Android crash.
		table.String("kind").Length(10)
		table.String("message").Length(1000)
		table.Text("stack").Nullable()
		table.String("source").Length(300).Nullable()
		table.Integer("app_version").Default(0)
		table.String("version_name").Length(30).Nullable()
		table.String("device").Length(150).Nullable()
		table.Timestamp("created_at").Nullable()

		table.Index("created_at")
	})
}
