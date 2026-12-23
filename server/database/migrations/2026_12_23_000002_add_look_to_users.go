package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addLookToUsers keeps each person's light or dark choice and the drawn picture they picked for their profile. An empty
// theme follows the admin's default, and an empty picture shows their Google photo or first letter.
func addLookToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("theme").Length(10).Nullable()
		table.String("avatar_icon").Length(20).Nullable()
	})
}
