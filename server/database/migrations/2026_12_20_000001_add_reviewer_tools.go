package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addReviewerTools adds what reviewers need for past papers and quality: when a question was approved, which question a
// duplicate was merged into, pairs a reviewer decided to keep apart, the reviewer's choice to be credited, and the monthly
// quality samples a second reviewer checks.
func addReviewerTools(ctx context.Context) error {
	err := schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.Timestamp("reviewed_at").Nullable()
		table.ForeignID("merged_into").Nullable().References("questions").NullOnDelete()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		// ReviewerCredit shows students "Checked by <name>" on the questions this reviewer approved.
		table.Boolean("reviewer_credit").Default(false)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "duplicate_dismissals", func(table *schema.Blueprint) {
		table.ID()
		// The pair is stored with the smaller id first, so each pair is kept apart once.
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.ForeignID("other_id").References("questions").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()

		table.Unique("question_id", "other_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "quality_samples", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.ForeignID("track_id").Nullable().Constrained().NullOnDelete()
		// Month is the first day of the month the sample was drawn for.
		table.Date("month")
		table.ForeignID("first_reviewer_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("second_reviewer_id").Nullable().References("users").NullOnDelete()
		table.String("verdict").Length(10).Default("pending")
		table.Text("note").Nullable()
		table.Timestamp("checked_at").Nullable()
		table.Timestamps()

		table.Unique("question_id", "month")
		table.Index("month", "verdict")
	})
}
