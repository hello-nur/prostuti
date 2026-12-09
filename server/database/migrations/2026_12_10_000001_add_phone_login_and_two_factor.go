package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPhoneLoginAndTwoFactor(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("email").Nullable().Change()
		table.DropColumn("api_token")
		table.String("phone").Length(20).Nullable().Unique()
		table.SmallInteger("class_no").Nullable()
		table.String("target_exam").Length(100).Nullable()
		table.Text("two_factor_secret").Nullable()
		table.Text("two_factor_recovery_codes").Nullable()
		table.Timestamp("two_factor_confirmed_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "phone_codes", func(table *schema.Blueprint) {
		table.ID()
		table.String("phone").Length(20)
		table.String("code_hash").Length(64)
		table.SmallInteger("attempts").Default(0)
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.String("ip").Length(45).Nullable()
		table.Timestamps()

		table.Index("phone", "created_at")
	})
}
