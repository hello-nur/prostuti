package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addStudyVersions lets students study in the Bangla or the English version of the curriculum: each student's choice,
// the second version of a question's text and of a chapter's name, and the subjects that both versions share as they
// are, such as Bangla, English and the job exams.
func addStudyVersions(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("study_version").Length(2).Default("bn")
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "subjects", func(table *schema.Blueprint) {
		table.Boolean("one_version").Default(false)
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "chapters", func(table *schema.Blueprint) {
		table.String("name_bn").Length(200).Nullable()
		table.String("name_en").Length(200).Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "question_translations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Unique().Constrained().CascadeOnDelete()
		table.String("language").Length(2)
		table.Text("stem")
		table.JSONB("options")
		table.JSONB("pairs")
		table.JSONB("parts")
		table.Text("explanation").Nullable()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// Only school, SSC, HSC and general knowledge subjects are taught in two versions.
	_, err = db.Exec(ctx, `update subjects set one_version = true
		where slug !~ '^(ssc|hsc|gk)_' and slug !~ '^c[0-9]+_(math|sci|bgs|ict)'`)

	return err
}
