package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// makeQuestionPapersWhole lets students open a paper as a whole: its name, who set it, how long it takes, its negative
// marks and when it was published. A paper across several subjects, such as a university unit's, has no subject and
// names the group it is for instead. Attempts remember the paper they came from.
func makeQuestionPapersWhole(ctx context.Context) error {
	err := schema.Alter(ctx, "question_papers", func(table *schema.Blueprint) {
		table.ForeignID("subject_id").Nullable().Change()
		table.ForeignID("track_id").Nullable().Constrained().NullOnDelete()
		table.String("institution").Length(150).Nullable()
		table.String("unit").Length(40).Nullable()
		table.String("name_en").Length(200).Nullable()
		table.String("name_bn").Length(200).Nullable()
		table.SmallInteger("duration_minutes").Nullable()
		table.Double("negative_mark").Default(0)
		table.Timestamp("published_at").Nullable()

		table.Index("published_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "attempts", func(table *schema.Blueprint) {
		table.ForeignID("paper_id").Nullable().References("question_papers").NullOnDelete()

		table.Index("user_id", "paper_id")
	})
}
