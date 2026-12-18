package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createNotificationsTables adds each student's inbox, the phones and browsers that receive push messages, each
// student's notification choices, and admin campaigns.
func createNotificationsTables(ctx context.Context) error {
	err := schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Platform is android (a Firebase token) or web (a browser's push endpoint with its keys).
		table.String("platform").Length(10)
		table.Text("endpoint").Unique()
		table.JSONB("keys").Nullable()
		table.Timestamps()

		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "notification_prefs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		// ReminderTime is the daily reminder in Bangladesh time, such as 19:00; empty means no daily reminder.
		table.String("reminder_time").Length(5).Nullable()
		table.Boolean("reminders").Default(true)
		table.Boolean("news").Default(true)
		table.Boolean("social").Default(true)
		table.Boolean("classes").Default(true)
		table.Boolean("push").Default(true)
		table.Boolean("email").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "campaigns", func(table *schema.Blueprint) {
		table.ID()
		table.String("title_en").Length(120)
		table.String("title_bn").Length(200)
		table.Text("body_en")
		table.Text("body_bn")
		table.String("url").Length(300).Nullable()
		// Audience lists levels, tracks, districts and school ids; an empty list means everyone.
		table.JSONB("audience")
		table.Timestamp("send_at")
		table.Timestamp("sent_at").Nullable()
		table.Integer("recipients").Default(0)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("send_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "inbox_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Kind is reminder, news, social, classes or account; students turn each kind but account off.
		table.String("kind").Length(20)
		table.String("title_en").Length(120)
		table.String("title_bn").Length(200)
		table.Text("body_en")
		table.Text("body_bn")
		table.String("url").Length(300).Nullable()
		table.ForeignID("campaign_id").Nullable().Constrained().CascadeOnDelete()
		// Dedupe stops the same message twice, such as one daily reminder per day.
		table.String("dedupe").Length(60).Nullable()
		// DeliverAt is when push and email go out: now, or the end of quiet hours.
		table.Timestamp("deliver_at")
		table.Timestamp("delivered_at").Nullable()
		table.Timestamp("read_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "dedupe")
		table.Index("user_id", "created_at")
		table.Index("delivered_at", "deliver_at")
	})
}
