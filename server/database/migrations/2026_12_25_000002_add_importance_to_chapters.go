package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addImportanceToChapters lets staff mark a chapter important (1) or most important (2) for the exam. SSC Physics starts
// with labels counted from 15 board papers: 2 for a chapter seen in 10 or more of them, 1 for 7 to 9.
func addImportanceToChapters(ctx context.Context) error {
	err := schema.Alter(ctx, "chapters", func(table *schema.Blueprint) {
		table.SmallInteger("importance").Default(0)
	})
	if err != nil {
		return err
	}
	for importance, numbers := range map[int][]int{2: {1, 2, 4, 7, 11}, 1: {3, 8, 10}} {
		_, err := db.Table("chapters").WhereIn("number", numbers).
			WhereIn("subject_id", db.Table("subjects").WhereEq("slug", "ssc_phy").Select("id")).
			Update(ctx, db.Values{"importance": importance})
		if err != nil {
			return err
		}
	}

	return nil
}
