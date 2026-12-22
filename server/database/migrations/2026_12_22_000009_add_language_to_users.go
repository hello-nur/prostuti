package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addLanguageToUsers keeps the language each person reads Prostuti in; empty follows the admin's default.
func addLanguageToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("language").Nullable()
	})
}
