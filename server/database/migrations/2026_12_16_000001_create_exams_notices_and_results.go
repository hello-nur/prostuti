package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createExamsNoticesAndResults adds phase 2 of the plan: notices, exams built by exam managers (mock tests anyone can
// take and live exams at a fixed time with ranks), and public exam results with roll-number search.
func createExamsNoticesAndResults(ctx context.Context) error {
	err := schema.Create(ctx, "notices", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(200)
		table.Text("body")
		table.String("link").Length(500).Nullable()
		table.String("level").Length(30).Nullable()
		table.Boolean("pinned").Default(false)
		table.Timestamp("published_at").Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("published_at")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("notices_seen_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "exams", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(200)
		table.Text("description").Nullable()
		table.String("kind").Length(10)
		table.ForeignID("track_id").Nullable().Constrained().NullOnDelete()
		table.SmallInteger("duration_minutes")
		table.Double("negative_mark").Default(0)
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.String("status").Length(10).Default("draft")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status", "kind", "starts_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "exam_questions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("exam_id").Constrained().CascadeOnDelete()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.Integer("position")

		table.Unique("exam_id", "question_id")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "attempts", func(table *schema.Blueprint) {
		table.ForeignID("exam_id").Nullable().Constrained().NullOnDelete()
		table.Index("exam_id", "submitted_at")
		// ClientRef names a batch of answers the app made offline, so sending it twice records it once.
		table.String("client_ref").Length(64).Nullable()
		table.Unique("user_id", "client_ref")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "result_sources", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(200)
		table.String("kind").Length(20)
		table.String("official_url").Length(500).Nullable()
		table.Date("result_date").Nullable()
		table.String("pdf_path").Length(500).Nullable()
		table.Text("note").Nullable()
		table.Integer("rolls_count").Default(0)
		table.String("status").Length(10).Default("draft")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "result_rolls", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("result_source_id").Constrained().CascadeOnDelete()
		table.String("roll").Length(20)

		table.Unique("result_source_id", "roll")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "saved_results", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("result_source_id").Nullable().Constrained().NullOnDelete()
		table.String("title").Length(200)
		table.String("roll").Length(20)
		table.String("outcome").Length(200)
		table.Timestamps()

		table.Index("user_id", "created_at")
		table.Unique("user_id", "result_source_id", "roll")
	})
}
