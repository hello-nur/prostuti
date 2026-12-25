package migrations

import (
	"context"

	"go.laravel.com/db"
)

// labelImportantHigherMathematicsChapters gives SSC Higher Mathematics its first labels, counted from part of 15 board
// papers (2025 and 2026) by the same rule as Physics: 2 for a chapter seen in 10 or more of them, 1 for 7 to 9. A label
// staff already set is kept.
func labelImportantHigherMathematicsChapters(ctx context.Context) error {
	for importance, numbers := range map[int][]int{2: {9, 11}, 1: {2, 7, 8, 10, 12}} {
		_, err := db.Table("chapters").WhereIn("number", numbers).WhereEq("importance", 0).
			WhereIn("subject_id", db.Table("subjects").WhereEq("slug", "ssc_hmath").Select("id")).
			Update(ctx, db.Values{"importance": importance})
		if err != nil {
			return err
		}
	}

	return nil
}
