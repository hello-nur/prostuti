package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createGuardianLinks lets parents follow a child: the child shares a code, and the parent gets a read-only weekly
// summary in the panel, by a private link, or by text message.
func createGuardianLinks(ctx context.Context) error {
	err := schema.Alter(ctx, "students", func(table *schema.Blueprint) {
		table.String("parent_code").Length(12).Nullable().Unique()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "guardian_links", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("guardian_id").References("users").CascadeOnDelete()
		table.ForeignID("student_id").References("users").CascadeOnDelete()
		// Token opens the read-only summary without signing in; it is in the weekly text message.
		table.String("token").Length(40).Unique()
		table.Boolean("weekly_sms").Default(false)
		// SMSLanguage is bn or en, the language of the weekly text.
		table.String("sms_language").Length(2).Default("bn")
		table.Timestamp("last_sent_at").Nullable()
		table.Timestamps()

		table.Unique("guardian_id", "student_id")
	})
}
