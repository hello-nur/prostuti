package migrations

import (
	"context"

	"go.laravel.com/db"
)

// labelImportantGlobalStudiesChapters gives SSC Bangladesh and Global Studies its first labels, counted from part of the
// 8 board papers of 2025 that could be read: 2 for a chapter seen in 6 or more of them, 1 for 5. A label staff already
// set is kept.
func labelImportantGlobalStudiesChapters(ctx context.Context) error {
	for importance, numbers := range map[int][]int{2: {9}, 1: {1, 5, 7, 8, 10, 12}} {
		_, err := db.Table("chapters").WhereIn("number", numbers).WhereEq("importance", 0).
			WhereIn("subject_id", db.Table("subjects").WhereEq("slug", "ssc_bgs").Select("id")).
			Update(ctx, db.Values{"importance": importance})
		if err != nil {
			return err
		}
	}

	return nil
}
