package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSearchArrivals counts the visitors that search engines and AI assistants send and the visits of their robots, and
// remembers which pages Bing was told about. None of it says who a visitor is.
func createSearchArrivals(ctx context.Context) error {
	err := schema.Create(ctx, "search_arrivals", func(table *schema.Blueprint) {
		table.ID()
		table.Date("day")
		table.String("source").Length(30)
		table.Integer("visits").Default(0)
		table.Unique("day", "source")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "robot_visits", func(table *schema.Blueprint) {
		table.ID()
		table.String("agent").Length(60).Unique()
		table.BigInteger("visits").Default(0)
		table.String("last_path").Length(200)
		table.Timestamp("last_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "announced_pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("path").Length(300).Unique()
		table.Timestamp("changed_at").Nullable()
		table.Timestamp("announced_at")
	})
}
