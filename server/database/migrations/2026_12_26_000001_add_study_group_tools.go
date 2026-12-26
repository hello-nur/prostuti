package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addStudyGroupTools gives study groups a leader who decides who comes in, shared practice, a weekly plan, posts with
// comments, and a badge for reaching the weekly goal.
func addStudyGroupTools(ctx context.Context) error {
	err := schema.Alter(ctx, "study_groups", func(table *schema.Blueprint) {
		table.String("exam_name").Length(80).Nullable()
		table.Date("exam_on").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "study_group_members", func(table *schema.Blueprint) {
		table.Boolean("muted").Default(false)
		// SilencedUntil is when a member the leader stopped from posting may write again.
		table.Timestamp("silenced_until").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "battles", func(table *schema.Blueprint) {
		table.ForeignID("study_group_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "study_group_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Status is asked (by code), invited (by the leader), declined (by the student), or refused (by the leader).
		table.String("status").Length(10)
		table.Timestamps()

		table.Unique("study_group_id", "user_id")
		table.Index("user_id", "status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "study_group_practices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("chapter_id").Nullable().Constrained().CascadeOnDelete()
		table.JSONB("question_ids")
		table.String("version").Length(5)
		table.Timestamps()

		table.Index("study_group_id", "created_at")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "study_group_sittings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_practice_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("attempt_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("study_group_practice_id", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "study_group_tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_id").Constrained().CascadeOnDelete()
		table.ForeignID("chapter_id").Constrained().CascadeOnDelete()
		// Week is the Saturday the plan's week starts on.
		table.Date("week")
		table.Timestamps()

		table.Unique("study_group_id", "week", "chapter_id")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "study_group_ticks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_task_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("study_group_task_id", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "study_group_posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// A comment has the post it is under as its parent.
		table.ForeignID("parent_id").Nullable().References("study_group_posts").CascadeOnDelete()
		// Kind is text (typed), ready (a ready-made message) or share (only a chapter or a question).
		table.String("kind").Length(10)
		table.String("body").Length(1000).Default("")
		// BodyBn is the Bangla half of a ready-made message.
		table.String("body_bn").Length(1000).Nullable()
		table.ForeignID("chapter_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("question_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("best_id").Nullable().References("study_group_posts").NullOnDelete()
		table.ForeignID("board_question_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("pinned_at").Nullable()
		table.Timestamp("edited_at").Nullable()
		// HiddenAt takes a post out of the group until staff have looked at it.
		table.Timestamp("hidden_at").Nullable()
		// CheckedAt is when staff put it back; after that only they can hide it.
		table.Timestamp("checked_at").Nullable()
		// Worry marks a post hidden for words about self-harm.
		table.Boolean("worry").Default(false)
		table.Timestamps()

		table.Index("study_group_id", "parent_id", "id")
		table.Index("parent_id")
		table.Index("user_id", "created_at")
		table.Index("hidden_at")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "study_group_post_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_post_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("reason").Length(300).Nullable()
		table.Timestamps()

		table.Unique("study_group_post_id", "user_id")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "study_group_reactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("study_group_post_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(12)
		table.Timestamps()

		table.Unique("study_group_post_id", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "badges", func(table *schema.Blueprint) {
		// Slug names a badge the app awards by itself, not through a quest.
		table.String("slug").Length(40).Nullable().Unique()
	})
	if err != nil {
		return err
	}
	now := time.Now()

	return db.Table("badges").Insert(ctx, db.Values{
		"slug": "group-goal", "name_en": "Team player", "name_bn": "দলের খেলোয়াড়", "icon": "🤝",
		"description_en": "Reached a study group's weekly goal together", "description_bn": "স্টাডি গ্রুপের সাপ্তাহিক লক্ষ্য একসাথে পূরণ",
		"created_at": now, "updated_at": now,
	})
}
