package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCurriculumVersions lets a group get a parallel version for a new NCTB curriculum, such as 2028: its own
// subjects and chapters, questions copied over from the old chapters that still apply, and a date from which new
// students of the group start on the new version. Students already on the old version stay on it.
func addCurriculumVersions(ctx context.Context) error {
	err := schema.Alter(ctx, "tracks", func(table *schema.Blueprint) {
		table.String("curriculum").Length(20).Default("2012")
		// ReplacedBy is the group's version for the next curriculum; from MovesOn, students who pick this group
		// start on that version instead.
		table.ForeignID("replaced_by").Nullable().References("tracks").NullOnDelete()
		table.Date("moves_on").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		// CopiedFrom is the old curriculum's question this one was copied from when its chapter was mapped.
		table.ForeignID("copied_from").Nullable().References("questions").NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "chapter_maps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("from_chapter_id").References("chapters").CascadeOnDelete()
		table.ForeignID("to_chapter_id").References("chapters").CascadeOnDelete()
		// Copied counts the questions copied across, over every time the map was applied.
		table.Integer("copied").Default(0)
		table.ForeignID("mapped_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("from_chapter_id", "to_chapter_id")
	})
}
