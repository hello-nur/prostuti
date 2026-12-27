package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addAIServices keeps the students' own keys for the services an admin adds, and makes room for those services' longer
// names in the log of requests.
func addAIServices(ctx context.Context) error {
	err := schema.Alter(ctx, "ai_requests", func(table *schema.Blueprint) {
		table.String("provider").Length(60).Change()
		table.String("model").Length(100).Change()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "added_ai_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("service").Length(60)
		table.Text("key")
		table.Timestamps()

		table.Unique("user_id", "service")
		table.Index("service")
	})
}
