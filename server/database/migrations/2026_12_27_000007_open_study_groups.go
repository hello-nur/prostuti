package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// openStudyGroups gives every study group a key of its own, public groups anyone of a suitable age can find, the
// leader's rules, moderators, posts that wait for the leader, photos and files, and a ban by staff.
func openStudyGroups(ctx context.Context) error {
	err := schema.Alter(ctx, "study_groups", func(table *schema.Blueprint) {
		// Key names the group for good, because names repeat. The invite code is a secret the leader can change.
		table.String("key").Length(8).Nullable()
		table.Boolean("public").Default(false)
		table.Boolean("approve_posts").Default(false)
		table.String("about").Length(300).Default("")
		table.Text("rules").Default("")
		table.String("cover").Length(20).Default("board")
		table.String("emblem").Length(20).Default("books")
		// Files is what staff decided about photos and files in this group; null follows the setting for all groups.
		table.Boolean("files").Nullable()
		table.Timestamp("banned_at").Nullable()
		table.String("ban_reason").Length(300).Nullable()
	})
	if err != nil {
		return err
	}
	for _, statement := range []string{
		`alter table study_groups alter column key set default translate(upper(substr(md5(random()::text), 1, 8)), '01', 'XY')`,
		`update study_groups set key = default`,
		`alter table study_groups alter column key set not null`,
		`alter table study_groups add constraint study_groups_key_unique unique (key)`,
		`create index study_groups_public_index on study_groups (id) where public and banned_at is null`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	err = schema.Alter(ctx, "study_group_members", func(table *schema.Blueprint) {
		table.Boolean("moderator").Default(false)
		// AgreedAt is when the member agreed to the group's rules as they are now.
		table.Timestamp("agreed_at").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "study_group_posts", func(table *schema.Blueprint) {
		// Waiting posts show only to their writer until the leader or a moderator approves them.
		table.Boolean("waiting").Default(false)
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "study_group_files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_post_id").Constrained().CascadeOnDelete()
		table.String("name").Length(150)
		table.String("mime").Length(100)
		table.Integer("size")
		table.Integer("width").Default(0)
		table.Integer("height").Default(0)
		table.String("path").Unique()
		// ExpiresAt is null for a file that stays, and PurgedAt is when the bytes were deleted.
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("purged_at").Nullable()
		table.Timestamps()

		table.Index("study_group_post_id")
		table.Index("purged_at", "expires_at")
	})
}
