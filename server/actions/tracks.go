package actions

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

// TrackHidden is the audit log action for hiding an open group. TracksOpenedBefore reads it back.
const TrackHidden = "track.hidden"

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

// TracksOpenedBefore lists the groups an admin has hidden from students. They were open until then, so they may be
// opened again whatever their gaps; the content target is only for groups that students have never seen.
func TracksOpenedBefore(ctx context.Context) (map[int64]bool, error) {
	ids, err := db.Table("audit_logs").WhereEq("action", TrackHidden).WhereEq("subject_type", "track").
		Distinct().Pluck[int64](ctx, "subject_id")
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}

	return out, nil
}
