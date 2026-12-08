package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("password").Nullable().Change()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()
		table.String("avatar").Length(500).Nullable()
		table.String("role").Length(20).Default("student")
		table.String("level").Length(30).Nullable()
		table.String("track").Length(40).Nullable()
		table.String("institution").Nullable()
		table.String("district").Length(60).Nullable()
		table.String("api_token").Length(64).Nullable().Unique()
		table.Timestamp("blocked_at").Nullable()

		table.Unique("provider", "provider_id")
		table.Index("role")
	})
}
