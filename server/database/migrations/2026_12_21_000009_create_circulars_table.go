package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createCircularsTable adds admission and job circulars: students see those for their group and get a reminder a few
// days before each deadline.
func createCircularsTable(ctx context.Context) error {
	err := schema.Create(ctx, "circulars", func(table *schema.Blueprint) {
		table.ID()
		// Kind is admission or job.
		table.String("kind").Length(10)
		table.String("title_en").Length(200)
		table.String("title_bn").Length(300)
		table.String("organisation").Length(200)
		table.String("slug").Length(120)
		table.Text("details").Nullable()
		table.Date("apply_from").Nullable()
		table.Timestamp("deadline")
		table.String("link").Length(500)
		// Tracks are the group slugs the circular is for; empty means everyone.
		table.JSONB("tracks").Default("[]")
		table.Boolean("published").Default(true)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("deadline")
	})
	if err != nil {
		return err
	}

	return grant(ctx, "circulars.manage", "admin")
}
