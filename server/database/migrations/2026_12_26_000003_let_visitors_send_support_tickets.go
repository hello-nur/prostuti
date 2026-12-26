package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// letVisitorsSendSupportTickets makes room in the support inbox for the public contact form, whose senders have no
// account: they leave a name and a mobile number or email instead.
func letVisitorsSendSupportTickets(ctx context.Context) error {
	return schema.Alter(ctx, "support_tickets", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().Change()
		table.String("guest_name").Length(100).Nullable()
		table.String("guest_contact").Length(255).Nullable()
	})
}
