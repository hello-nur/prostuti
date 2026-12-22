package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addAdaptiveDifficulty stores each question's measured difficulty and how well it separates strong students from weak
// ones, each student's ability per subject, and a per-group switch for adaptive Daily Dose picking.
func addAdaptiveDifficulty(ctx context.Context) error {
	err := schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		// DifficultyLogit is the Rasch difficulty from students' answers: 0 is average, higher is harder.
		table.Float("difficulty_logit").Nullable()
		// Discrimination is the correlation between getting this question right and doing well in its subject.
		table.Float("discrimination").Nullable()
		table.Timestamp("stats_at").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "tracks", func(table *schema.Blueprint) {
		table.Boolean("adaptive").Default(false)
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "abilities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		// Theta is the student's ability on the same scale as DifficultyLogit.
		table.Float("theta")
		table.Integer("answered")
		table.Timestamps()

		table.Unique("user_id", "subject_id")
	})
	if err != nil {
		return err
	}

	return grant(ctx, "adaptive.manage", "admin")
}
