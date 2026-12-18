package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSheetsReportsAndExperiments adds a one-page formula and summary sheet to each chapter, students' reports on other
// students for moderators, and the A/B switches that show a feature to a share of students.
func addSheetsReportsAndExperiments(ctx context.Context) error {
	err := schema.Alter(ctx, "chapters", func(table *schema.Blueprint) {
		// Sheet is short Markdown: headings, bullets and paragraphs that fit one A4 page.
		table.Text("sheet").Default("")
		table.Timestamp("sheet_updated_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("reported_id").References("users").CascadeOnDelete()
		table.String("reason").Length(300).Default("")
		// Place says where the student saw the other: group, friends or challenge.
		table.String("place").Length(20).Default("")
		// Status is open until a moderator warns, blocks or dismisses.
		table.String("status").Length(10).Default("open")
		table.ForeignID("handled_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("reported_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "experiments", func(table *schema.Blueprint) {
		table.ID()
		// Key is what the code checks, such as daily_dose_v2; it never changes, so a student stays in the same group.
		table.String("key").Length(60).Unique()
		table.String("name").Length(120)
		table.Text("notes").Nullable()
		// Percent of students who see the feature.
		table.Integer("percent").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
}
