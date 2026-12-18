package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createErrorEventsAndDeploysTables(ctx context.Context) error {
	err := schema.Create(ctx, "error_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("method").Length(10)
		table.String("path").Length(500)
		table.Text("message")
		table.Timestamp("created_at")

		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "deploys", func(table *schema.Blueprint) {
		table.ID()
		table.String("kind").Length(10)
		table.String("commit").Length(64).Nullable()
		table.Timestamp("created_at")
	})
}
