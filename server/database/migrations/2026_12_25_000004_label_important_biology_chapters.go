package migrations

import (
	"context"

	"go.laravel.com/db"
)

// labelImportantBiologyChapters gives SSC Biology its first labels, counted from part of 15 board papers (2025 and
// 2026) by the same rule as Physics: 2 for a chapter seen in 10 or more of them, 1 for 7 to 9. A label staff already
// set is kept.
func labelImportantBiologyChapters(ctx context.Context) error {
	for importance, numbers := range map[int][]int{2: {2, 3, 4, 12}, 1: {1, 5, 11, 13}} {
		_, err := db.Table("chapters").WhereIn("number", numbers).WhereEq("importance", 0).
			WhereIn("subject_id", db.Table("subjects").WhereEq("slug", "ssc_bio").Select("id")).
			Update(ctx, db.Values{"importance": importance})
		if err != nil {
			return err
		}
	}

	return nil
}
