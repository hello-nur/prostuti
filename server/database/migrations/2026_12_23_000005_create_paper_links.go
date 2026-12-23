package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPaperLinks lists board question papers that other sites show, one row for a subject and year. Only the address
// and what the page holds are kept, as the papers stay on those sites.
func createPaperLinks(ctx context.Context) error {
	return schema.Create(ctx, "paper_links", func(table *schema.Blueprint) {
		table.ID()
		// Level is ssc or hsc. Tracks are the groups that sit the subject; empty means every group.
		table.String("level").Length(10)
		table.JSONB("tracks").Default("[]")
		table.String("subject_en").Length(150)
		table.String("subject_bn").Length(150)
		table.Integer("year")
		// The boards whose multiple-choice and written papers the page has.
		table.JSONB("mcq_boards").Default("[]")
		table.JSONB("cq_boards").Default("[]")
		table.String("source_name").Length(150)
		table.String("link").Length(700)
		table.Boolean("hidden").Default(false)
		table.Timestamps()

		// One page can list both papers of a subject.
		table.Unique("link", "subject_en")
		table.Index("level", "year")
	})
}
