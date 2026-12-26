package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPanelColorToUsers keeps the color each person picked for their panel; empty is Prostuti's green.
func addPanelColorToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("panel_color").Length(20).Nullable()
	})
}
