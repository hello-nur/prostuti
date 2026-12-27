package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createReceipts adds the money that really arrived, which payments are compared with, and the phones that report it.
func createReceipts(ctx context.Context) error {
	err := schema.Alter(ctx, "plan_payments", func(table *schema.Blueprint) {
		// TrialUntil is until when the plan is on while the payment is looked for.
		table.Timestamp("trial_until").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "receipts", func(table *schema.Blueprint) {
		table.ID()
		table.String("method").Length(10)
		table.String("trx_id").Length(40)
		table.BigInteger("poisha")
		table.String("sender").Length(60).Default("")
		// Source is phone or staff.
		table.String("source").Length(10)
		table.ForeignID("payment_id").Nullable().Unique().References("plan_payments").NullOnDelete()
		table.ForeignID("added_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("method", "trx_id")
		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "payment_phones", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(60)
		table.Text("secret")
		table.Timestamp("seen_at").Nullable()
		table.Timestamp("unread_at").Nullable()
		table.Timestamps()
	})
}
