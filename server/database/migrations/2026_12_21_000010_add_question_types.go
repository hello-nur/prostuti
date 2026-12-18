package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addQuestionTypes makes room for picture, match, fill-in, true/false, ordering and listening questions: a sound clip
// on the question, a picture and a matching item on each option, and a typed or arranged answer on each attempt answer.
func addQuestionTypes(ctx context.Context) error {
	err := schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.String("audio_path").Length(300).Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "question_options", func(table *schema.Blueprint) {
		table.String("image_path").Length(300).Nullable()
		// MatchText is the right-hand item a match question pairs with this option.
		table.String("match_text").Length(500).Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "attempt_answers", func(table *schema.Blueprint) {
		// Response is what the student typed, arranged or paired, for questions answered without picking one option.
		table.JSONB("response").Nullable()
	})
}
