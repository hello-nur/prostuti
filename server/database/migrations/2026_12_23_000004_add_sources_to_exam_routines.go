package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/official"
)

// addSourcesToExamRoutines keeps where a paper's date was collected from, which students see beside it. It also hides the
// marking guides written for examiners; staff can show them again for each official source.
func addSourcesToExamRoutines(ctx context.Context) error {
	err := schema.Alter(ctx, "exam_routines", func(table *schema.Blueprint) {
		table.String("source_name").Length(150).Nullable()
		table.String("source_link").Length(500).Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "official_sources", func(table *schema.Blueprint) {
		table.Boolean("hide_guides").Default(true)
	})
	if err != nil {
		return err
	}
	_, err = db.Table("official_items").WhereRaw("title ~* ?", official.GuidePattern).Update(ctx, db.Values{"hidden": true})

	return err
}
