package migrations

import (
	"context"

	"go.laravel.com/db"
)

// labelImportantMathematicsChapters gives SSC Mathematics its first labels, counted from the first 10 of the 30 multiple
// choice questions of 14 board papers (2025 and 2026). The chapters seen in 7 to 9 of them are important. None was seen
// in 10, the number that makes a chapter most important in the science subjects. A label staff already set is kept.
func labelImportantMathematicsChapters(ctx context.Context) error {
	_, err := db.Table("chapters").WhereIn("number", []int{2, 3, 4, 6, 8, 9, 11, 16, 17}).WhereEq("importance", 0).
		WhereIn("subject_id", db.Table("subjects").WhereEq("slug", "ssc_math").Select("id")).
		Update(ctx, db.Values{"importance": 1})

	return err
}
