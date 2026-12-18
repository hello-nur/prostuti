package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSMSSendsAndSponsors counts the text messages sent, for the cost dashboard, and stores the sponsors credited on
// track pages.
func createSMSSendsAndSponsors(ctx context.Context) error {
	err := schema.Create(ctx, "sms_sends", func(table *schema.Blueprint) {
		table.ID()
		// Purpose is sign-in, alert or test.
		table.String("purpose").Length(20)
		// Segments is how many SMS parts the gateway bills: 160 plain letters or 70 Bangla letters each.
		table.Integer("segments").Default(1)
		table.Boolean("ok").Default(false)
		table.Timestamps()

		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "sponsors", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.String("logo_path").Nullable()
		table.String("link").Length(500)
		// Tracks are the groups whose public page credits the sponsor; Class 1–5 groups never do.
		table.JSONB("tracks").Default("[]")
		table.Boolean("active").Default(true)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
