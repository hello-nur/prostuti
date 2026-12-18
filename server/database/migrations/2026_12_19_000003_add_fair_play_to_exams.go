package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addFairPlayToExams adds per-exam shuffling, a late-entry window, one device per sitting, a count of times a student
// left the exam screen, and merit lists that exam managers publish and that never change afterwards.
func addFairPlayToExams(ctx context.Context) error {
	err := schema.Alter(ctx, "exams", func(table *schema.Blueprint) {
		table.Boolean("shuffle_questions").Default(false)
		table.Boolean("shuffle_options").Default(false)
		// EntryMinutes is how long after the start a student may still begin; null lets them begin until the end.
		table.Integer("entry_minutes").Nullable()
		table.Boolean("one_device").Default(false)
		table.Timestamp("merit_published_at").Nullable()
		table.ForeignID("merit_published_by").Nullable().References("users").NullOnDelete()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "attempts", func(table *schema.Blueprint) {
		// DeviceID is set only on sittings of one-device exams: the device that may answer.
		table.String("device_id").Length(80).Nullable()
		table.Integer("exits").Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "attempt_answers", func(table *schema.Blueprint) {
		// OptionOrder is the order this student sees the options in, when the exam shuffles them.
		table.JSONB("option_order").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "exam_merits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("exam_id").Constrained().CascadeOnDelete()
		table.Integer("rank")
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.String("district").Nullable()
		table.Double("score")
		table.Integer("correct")
		table.Integer("wrong")
		table.Integer("seconds")

		table.Index("exam_id", "rank")
	})
	if err != nil {
		return err
	}

	// Live exams that ended before merit lists existed already showed their ranks, so they keep them, frozen now.
	_, err = db.Exec(ctx, `insert into exam_merits (exam_id, rank, user_id, name, district, score, correct, wrong, seconds)
		select a.exam_id,
			cast(rank() over (partition by a.exam_id order by a.score desc, a.submitted_at - a.started_at asc) as integer),
			a.user_id, u.name, s.district, a.score, a.correct, a.wrong,
			cast(extract(epoch from (a.submitted_at - a.started_at)) as integer)
		from attempts a
		join exams e on e.id = a.exam_id
		join users u on u.id = a.user_id
		left join students s on s.user_id = a.user_id
		where e.kind = 'live' and e.ends_at < now() and a.submitted_at is not null`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update exams set merit_published_at = ends_at where kind = 'live' and ends_at < now()`)

	return err
}
