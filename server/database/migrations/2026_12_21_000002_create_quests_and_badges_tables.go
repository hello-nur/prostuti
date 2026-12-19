package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createQuestsAndBadgesTables adds quests built in the admin panel from tracked study events, the badges they award, and
// each student's progress.
func createQuestsAndBadgesTables(ctx context.Context) error {
	err := schema.Create(ctx, "badges", func(table *schema.Blueprint) {
		table.ID()
		table.String("name_en").Length(80)
		table.String("name_bn").Length(120)
		table.String("description_en").Length(300).Nullable()
		table.String("description_bn").Length(400).Nullable()
		table.String("icon").Length(16).Default("🏅")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "quests", func(table *schema.Blueprint) {
		table.ID()
		table.String("title_en").Length(150)
		table.String("title_bn").Length(200)
		// Goal is answers, mocks, mastered or streak; Target is the number to reach.
		table.String("goal").Length(20)
		table.Integer("target").Default(1)
		table.ForeignID("subject_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("chapter_id").Nullable().Constrained().NullOnDelete()
		// Period is day, week or season; a season runs from starts_on to ends_on.
		table.String("period").Length(10)
		table.Date("starts_on").Nullable()
		table.Date("ends_on").Nullable()
		table.Integer("xp").Default(0)
		table.ForeignID("badge_id").Nullable().Constrained().NullOnDelete()
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "quest_progress", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("quest_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// PeriodKey names the day, week or season the progress counts toward.
		table.String("period_key").Length(20)
		table.Integer("progress").Default(0)
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Unique("quest_id", "user_id", "period_key")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_badges", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("badge_id").Constrained().CascadeOnDelete()
		table.ForeignID("quest_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("awarded_at")

		table.Unique("user_id", "badge_id")
	})
	if err != nil {
		return err
	}

	return grant(ctx, "quests.manage", "admin")
}
