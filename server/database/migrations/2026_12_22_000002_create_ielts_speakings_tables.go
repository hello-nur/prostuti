package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createIELTSSpeakingsTables stores IELTS Speaking practice tests: the questions of each part, the student's
// recordings until they are scored, the transcripts, and the AI's bands.
func createIELTSSpeakingsTables(ctx context.Context) error {
	err := schema.Create(ctx, "ielts_speakings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Status is recording while the student answers, then pending while the AI scores, then scored or failed.
		table.String("status").Length(10).Default("recording")
		// Keep is the student's choice to keep their recordings after scoring; otherwise they are deleted.
		table.Boolean("keep").Default(false)
		// Bands holds fluency and coherence, lexical resource, grammar, pronunciation and the overall band.
		table.JSONB("bands").Nullable()
		table.Text("feedback_en").Nullable()
		table.Text("feedback_bn").Nullable()
		table.String("error").Length(500).Nullable()
		table.Timestamp("scored_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "ielts_speaking_answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("ielts_speaking_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		// Part is 1 (interview), 2 (long turn from a cue card) or 3 (discussion).
		table.SmallInteger("part")
		table.SmallInteger("position")
		// AudioPath is on the private disk until scoring ends, unless the student keeps it.
		table.String("audio_path").Nullable()
		table.Text("transcript").Nullable()
		table.Float("seconds").Default(0)
		table.Timestamps()

		table.Unique("ielts_speaking_id", "question_id")
	})
}
