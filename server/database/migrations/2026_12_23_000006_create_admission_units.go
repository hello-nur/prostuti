package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAdmissionUnits adds the university units students prepare for, and the past papers of each that other sites
// show. Only the address of such a paper and its source's name are kept. A circular can name the unit its dates are for.
func createAdmissionUnits(ctx context.Context) error {
	err := schema.Create(ctx, "admission_units", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(60).Unique()
		table.String("university").Length(200)
		// Short is the university's short name, such as ঢাবি.
		table.String("short").Length(40)
		table.String("name").Length(150)
		// Institution and unit are the names the site's own past papers use, such as DU and A.
		table.String("institution").Length(100)
		table.String("unit").Length(40).Nullable()
		// Subjects are subject slugs. Tracks are the groups whose subjects the unit tests.
		table.JSONB("subjects").Default("[]")
		table.JSONB("tracks").Default("[]")
		table.Integer("questions").Default(50)
		table.Integer("minutes").Default(50)
		table.Decimal("negative_mark", 4, 2).Default(0)
		table.String("link").Length(500)
		// Where the list of subjects comes from.
		table.String("source_name").Length(150).Nullable()
		table.String("source_link").Length(700).Nullable()
		table.Integer("sort").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "admission_papers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admission_unit_id").References("admission_units").CascadeOnDelete()
		// Session is 2025-26, or empty for a page with many years together.
		table.String("session").Length(20).Nullable()
		table.String("title").Length(200).Nullable()
		table.Integer("questions").Nullable()
		table.String("source_name").Length(150)
		table.String("link").Length(700)
		// Seed is the address a deploy added the row with, so a deploy never adds one again that staff changed.
		table.String("seed").Length(700).Nullable().Unique()
		table.Boolean("hidden").Default(false)
		table.Timestamps()

		table.Index("admission_unit_id")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "circulars", func(table *schema.Blueprint) {
		table.ForeignID("admission_unit_id").Nullable().References("admission_units").NullOnDelete()
	})
}
