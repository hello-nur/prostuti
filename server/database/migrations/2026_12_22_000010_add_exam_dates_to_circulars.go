package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addExamDatesToCirculars gives each circular the dates after applying: admit card, exam and result. Students follow
// the exams they will take to be reminded of them.
func addExamDatesToCirculars(ctx context.Context) error {
	err := schema.Alter(ctx, "circulars", func(table *schema.Blueprint) {
		table.Date("admit_card_on").Nullable()
		table.Date("exam_on").Nullable()
		// Exam time is a Bangladesh time such as 10:00, empty until it is announced.
		table.String("exam_time").Nullable()
		table.Date("result_on").Nullable()
		table.Boolean("dates_tentative").Default(false)
		table.Index("exam_on")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "circular_follows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("circular_id").References("circulars").CascadeOnDelete()
		table.Timestamps()

		table.Unique("user_id", "circular_id")
		table.Index("circular_id")
	})
}
