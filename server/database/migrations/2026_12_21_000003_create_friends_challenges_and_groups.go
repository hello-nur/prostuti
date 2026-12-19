package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createFriendsChallengesAndGroups adds friends (by friend code, or by phone contacts when both agreed), ten-question
// challenges between two friends, and study groups of up to twenty with a shared weekly goal.
func createFriendsChallengesAndGroups(ctx context.Context) error {
	err := schema.Alter(ctx, "students", func(table *schema.Blueprint) {
		table.String("friend_code").Length(12).Nullable().Unique()
		// Findable lets friends who have the student's number in their phone contacts find them.
		table.Boolean("findable").Default(false)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "friendships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("friend_id").References("users").CascadeOnDelete()
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "friend_id")
		table.Index("friend_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "challenges", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("from_id").References("users").CascadeOnDelete()
		table.ForeignID("to_id").References("users").CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.JSONB("question_ids")
		table.ForeignID("from_attempt_id").Nullable().References("attempts").NullOnDelete()
		table.ForeignID("to_attempt_id").Nullable().References("attempts").NullOnDelete()
		table.Timestamps()

		table.Index("from_id", "created_at")
		table.Index("to_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "study_groups", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(60)
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.String("invite_code").Length(12).Unique()
		// WeeklyGoal is the XP the members aim to earn together each week.
		table.Integer("weekly_goal").Default(500)
		table.Integer("reports").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "study_group_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("study_group_id", "user_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "study_group_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("reason").Length(300).Nullable()
		table.Timestamps()

		table.Unique("study_group_id", "user_id")
	})
}
