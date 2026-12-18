package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createMasteryTable adds each student's level in each chapter, and in each topic when the questions have one.
func createMasteryTable(ctx context.Context) error {
	err := schema.Create(ctx, "mastery", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("chapter_id").Constrained().CascadeOnDelete()
		table.ForeignID("topic_id").Nullable().Constrained().CascadeOnDelete()
		table.Integer("answered").Default(0)
		table.Integer("correct").Default(0)
		// Accuracy is the share right over the latest answers; Score is that after the fall for weeks without practice.
		table.Float("accuracy").Default(0)
		table.Float("score").Default(0)
		table.SmallInteger("days").Default(0)
		table.SmallInteger("level").Default(0)
		table.Date("last_on").Nullable()
		table.Timestamps()

		table.Index("user_id", "level")
	})
	if err != nil {
		return err
	}
	// One row for the chapter as a whole (no topic) and one for each topic.
	_, err = db.Exec(ctx, `create unique index mastery_user_chapter_topic on mastery (user_id, chapter_id, topic_id) nulls not distinct`)

	return err
}
