package migrations

import (
	"context"

	"go.laravel.com/db"
)

// correctHelpAboutLabels stops the starter Help article promising a label on imported questions; only AI-written ones carry one.
func correctHelpAboutLabels(ctx context.Context) error {
	_, err := db.Exec(ctx, `update help_articles set body_en = replace(body_en, ?, ?), body_bn = replace(body_bn, ?, ?)
		where position(? in body_en) > 0 or position(? in body_bn) > 0`,
		"A label shows which ones.", "A label shows the ones AI wrote.",
		"কোনগুলো, তা চিহ্ন দেখে বুঝবে।", "কোনগুলো AI-এর লেখা, তা চিহ্ন দেখে বুঝবে।",
		"A label shows which ones.", "কোনগুলো, তা চিহ্ন দেখে বুঝবে।")

	return err
}
