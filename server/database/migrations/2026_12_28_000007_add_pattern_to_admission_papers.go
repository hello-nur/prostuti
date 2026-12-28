package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPatternToAdmissionPapers keeps how many questions a past admission paper asked from each chapter, so the site can
// make a test like it from its own questions. The paper's own questions are never kept.
func addPatternToAdmissionPapers(ctx context.Context) error {
	return schema.Alter(ctx, "admission_papers", func(table *schema.Blueprint) {
		table.JSONB("pattern").Default("[]")
	})
}
