package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createStudentsTable moves the study profile out of users, so users holds only what everyone needs to sign in.
func createStudentsTable(ctx context.Context) error {
	err := schema.Create(ctx, "students", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("level").Length(30).Nullable()
		table.String("track").Length(40).Nullable()
		table.SmallInteger("class_no").Nullable()
		table.String("target_exam").Length(100).Nullable()
		table.String("institution").Nullable()
		table.String("district").Length(60).Nullable()
		table.String("guardian_phone").Length(20).Nullable()
		table.Timestamps()

		table.Index("level", "track")
		table.Index("district")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `insert into students (user_id, level, track, class_no, target_exam, institution, district, created_at, updated_at)
		select id, level, track, class_no, target_exam, institution, district, created_at, updated_at
		from users
		where level is not null or track is not null or institution is not null or district is not null or class_no is not null or target_exam is not null`)
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("level", "track", "class_no", "target_exam", "institution", "district")
		table.Timestamp("phone_verified_at").Nullable()
		table.Boolean("must_change_password").Default(false)
		table.Timestamp("last_login_at").Nullable()
	})
	if err != nil {
		return err
	}

	// Phones on file so far were all added by signing in with a texted code.
	_, err = db.Exec(ctx, "update users set phone_verified_at = created_at where phone is not null")

	return err
}
