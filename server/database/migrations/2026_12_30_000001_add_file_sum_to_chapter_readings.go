package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addFileSumToChapterReadings remembers which text of the project's files a chapter was last given, so that a chapter staff
// only published still follows its file, and one they rewrote does not.
func addFileSumToChapterReadings(ctx context.Context) error {
	return schema.Alter(ctx, "chapter_readings", func(table *schema.Blueprint) {
		table.String("file_sum").Length(64).Nullable()
	})
}
