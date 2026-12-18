package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSchoolsTable adds the list of schools students pick from, for weekly school battles. The free-text
// students.institution column stays for older answers.
func createSchoolsTable(ctx context.Context) error {
	err := schema.Create(ctx, "schools", func(table *schema.Blueprint) {
		table.ID()
		table.String("name_en").Length(200)
		table.String("name_bn").Length(250)
		table.String("eiin").Length(12).Nullable().Unique()
		// Type is school, college, madrasah, university or other.
		table.String("type").Length(20).Default("school")
		table.String("district").Length(60)
		table.String("upazila").Length(80).Nullable()
		table.Timestamps()

		table.Index("district")
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "students", func(table *schema.Blueprint) {
		table.ForeignID("school_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	return grant(ctx, "schools.manage", "admin")
}
