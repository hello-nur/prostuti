package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addTracksSwitchAndIELTSWriting lets admins keep a new group hidden from students until its content is ready, and
// stores IELTS Writing answers with the AI's band scores.
func addTracksSwitchAndIELTSWriting(ctx context.Context) error {
	err := schema.Alter(ctx, "tracks", func(table *schema.Blueprint) {
		table.Boolean("active").Default(true)
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "ielts_writings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		// Task is 1 (describe a chart or diagram, 150 words) or 2 (an essay, 250 words).
		table.Integer("task")
		table.Text("essay")
		table.Integer("words")
		// Status is pending while the AI scores, then scored or failed.
		table.String("status").Length(10).Default("pending")
		// Bands holds the four public criteria and the overall band.
		table.JSONB("bands").Nullable()
		table.Text("feedback_en").Nullable()
		table.Text("feedback_bn").Nullable()
		table.String("error").Length(500).Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
}
