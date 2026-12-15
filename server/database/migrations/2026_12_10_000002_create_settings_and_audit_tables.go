package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsAndAuditTables(ctx context.Context) error {
	err := schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(50).Unique()
		table.Text("value")
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("action").Length(60)
		table.String("subject_type").Length(40).Nullable()
		table.BigInteger("subject_id").Nullable()
		table.JSONB("changes").Nullable()
		table.String("ip").Length(45).Nullable()
		table.Timestamps()

		table.Index("created_at")
		table.Index("subject_type", "subject_id")
	})
}
