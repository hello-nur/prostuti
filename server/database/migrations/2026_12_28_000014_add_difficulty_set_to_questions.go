package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addDifficultySetToQuestions tells a difficulty that a person chose from the default 3 and the AI's own guess, and gives
// the questions that were already measured the level their answers show.
func addDifficultySetToQuestions(ctx context.Context) error {
	err := schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		// DifficultySet is whether a person chose the difficulty. The nightly job then leaves it alone.
		table.Boolean("difficulty_set").Default(false)
	})
	if err != nil {
		return err
	}
	// Until now everything but the AI's questions was saved as 3 unless someone chose another level.
	if _, err := db.Exec(ctx, `update questions set difficulty_set = true
		where difficulty <> 3 and origin <> 'ai' and created_by is not null`); err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update questions set difficulty = cast(least(greatest(round(3 + difficulty_logit / 0.8), 1), 5) as integer)
		where difficulty_logit is not null and not difficulty_set`)

	return err
}
