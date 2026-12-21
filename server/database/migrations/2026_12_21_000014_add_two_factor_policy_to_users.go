package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTwoFactorPolicyToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("two_factor_policy").Length(10).Default("inherit")
	})
}
