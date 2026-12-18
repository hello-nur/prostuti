package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTeachersAndClasses adds teacher applications that an admin approves, teachers' classes with an invite code, and
// the practice sets, mocks and chapters they assign with due dates.
func createTeachersAndClasses(ctx context.Context) error {
	err := schema.Create(ctx, "teacher_applications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Nullable().Constrained().NullOnDelete()
		table.String("note").Length(500).Nullable()
		// Status is pending, approved or rejected.
		table.String("status").Length(10).Default("pending")
		table.ForeignID("decided_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("decided_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "classrooms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("teacher_id").References("users").CascadeOnDelete()
		table.ForeignID("school_id").Nullable().Constrained().NullOnDelete()
		table.String("name").Length(80)
		table.String("invite_code").Length(12).Unique()
		table.Timestamps()

		table.Index("teacher_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "classroom_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("classroom_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("classroom_id", "user_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("classroom_id").Constrained().CascadeOnDelete()
		// Kind is practice (a set of questions), mock (a timed test) or chapter (practise until the chapter is Practised).
		table.String("kind").Length(10)
		table.String("title").Length(150)
		table.ForeignID("subject_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("chapter_id").Nullable().Constrained().CascadeOnDelete()
		table.Integer("count").Default(10)
		table.Integer("minutes").Nullable()
		table.Timestamp("due_at")
		table.Timestamps()

		table.Index("classroom_id", "due_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "assignment_attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("assignment_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("attempt_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Unique("assignment_id", "user_id")
	})
	if err != nil {
		return err
	}

	if err := grant(ctx, "teachers.approve", "admin"); err != nil {
		return err
	}

	// Admins hold it too, so they may give the Teacher role from the staff screen.
	return grant(ctx, "classes.teach", "teacher", "admin")
}
