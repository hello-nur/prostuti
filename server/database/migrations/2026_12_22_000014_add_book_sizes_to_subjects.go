package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addBookSizesToSubjects keeps how large each textbook's file is, in megabytes: Google Drive cannot preview the largest
// ones, so those are not opened inside the site.
func addBookSizesToSubjects(ctx context.Context) error {
	return schema.Alter(ctx, "subjects", func(table *schema.Blueprint) {
		table.Integer("book_bn_mb").Nullable()
		table.Integer("book_en_mb").Nullable()
	})
}
