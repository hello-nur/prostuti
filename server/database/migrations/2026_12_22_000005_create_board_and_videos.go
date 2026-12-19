package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createBoardAndVideos adds the Ask a teacher board, where approved teachers answer students' questions after a
// moderator lets them through, and a short video explainer on each topic, shown under its concept card.
func createBoardAndVideos(ctx context.Context) error {
	err := schema.Alter(ctx, "topics", func(table *schema.Blueprint) {
		// VideoURL is a YouTube link; VideoPath an uploaded file on the public disk. A topic has one or neither.
		table.String("video_url").Length(300).Nullable()
		table.String("video_path").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "board_questions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("chapter_id").Nullable().Constrained().NullOnDelete()
		table.Text("body")
		// Status is pending until a moderator approves or rejects it; only approved questions are shown.
		table.String("status").Length(20).Default("pending")
		table.ForeignID("moderated_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("moderated_at").Nullable()
		table.Timestamps()

		table.Index("status", "subject_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "board_answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("board_question_id").Constrained().CascadeOnDelete()
		table.ForeignID("teacher_id").References("users").CascadeOnDelete()
		table.Text("body")
		// Hidden answers stay for the record but students no longer see them.
		table.Boolean("hidden").Default(false)
		// CardTopicID is the topic whose concept card was made from this answer.
		table.ForeignID("card_topic_id").Nullable().References("topics").NullOnDelete()
		table.Timestamps()
	})
}
