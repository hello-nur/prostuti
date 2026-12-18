package actions

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

// TrackGaps counts, for each group, the chapters of its subjects that have fewer published questions than target.
// A group with no gaps has met its content target and may be switched on for students.
func TrackGaps(ctx context.Context, target int) (map[int64]int, error) {
	rows, err := db.Select[struct {
		TrackID int64 `db:"track_id"`
		Gaps    int   `db:"gaps"`
	}](ctx, `select st.track_id, cast(count(*) filter (where coalesce(n.published, 0) < ?) as integer) as gaps
		from subject_track st join chapters c on c.subject_id = st.subject_id
		left join (select chapter_id, count(*) as published from questions where status = ? group by chapter_id) n on n.chapter_id = c.id
		group by st.track_id`, target, models.Published)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]int, len(rows))
	for _, r := range rows {
		out[r.TrackID] = r.Gaps
	}

	return out, nil
}
