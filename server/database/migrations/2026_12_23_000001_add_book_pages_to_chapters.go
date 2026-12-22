package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addBookPagesToChapters keeps where each chapter is in the subject's textbook files, so Read opens only those pages,
// and the number the Android app knows a chapter by when the website follows the textbook's own numbering.
func addBookPagesToChapters(ctx context.Context) error {
	return schema.Alter(ctx, "chapters", func(table *schema.Blueprint) {
		table.Integer("book_bn_from").Nullable()
		table.Integer("book_bn_to").Nullable()
		table.Integer("book_en_from").Nullable()
		table.Integer("book_en_to").Nullable()
		table.Timestamp("book_pages_at").Nullable()
		table.Integer("app_number").Nullable()
	})
}
