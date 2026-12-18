package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCurriculumToSubjectsAndChapters tags the syllabus with the NCTB curriculum it follows. Everything so far follows 2012.
func addCurriculumToSubjectsAndChapters(ctx context.Context) error {
	for _, table := range []string{"subjects", "chapters"} {
		err := schema.Alter(ctx, table, func(table *schema.Blueprint) {
			table.String("curriculum").Default("2012").Index()
		})
		if err != nil {
			return err
		}
	}

	return nil
}
