package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBornOnToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Date("born_on").Nullable()
	})
}
