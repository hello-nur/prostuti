package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createGuides keeps the About page and the guides to exams, which anyone can read.
func createGuides(ctx context.Context) error {
	return schema.Create(ctx, "guides", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(100).Unique()
		table.String("title_bn").Length(200)
		table.String("title_en").Length(200)
		table.Text("description_bn").Default("")
		table.Text("description_en").Default("")
		table.Text("body_bn")
		table.Text("body_en")
		table.JSONB("sources").Default("[]")
		table.String("practice").Length(200).Default("")
		table.Date("checked_on").Nullable()
		table.Boolean("published").Default(false)
		table.Integer("sort").Default(0)
		table.String("file_sum").Length(64).Default("")
		table.Timestamps()
	})
}
