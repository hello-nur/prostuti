package seo

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
)

// SubjectPaths are the main addresses of the subjects, by id. Many groups can share a subject, and its page opens under
// each of them; search engines are given the one under the first group, so that they do not see the same page many times.
func SubjectPaths(ctx context.Context) (map[int64]string, error) {
	paths, err := cache.Remember(ctx, "seo:subject-paths", 10*time.Minute, func(ctx context.Context) (map[int64]string, error) {
		rows, err := db.Select[struct {
			ID   int64  `db:"id"`
			Path string `db:"path"`
		}](ctx, `select distinct on (s.id) s.id, '/learn/' || l.slug || '/' || t.slug || '/' || s.slug as path
			from subjects s join subject_track st on st.subject_id = s.id join tracks t on t.id = st.track_id
			join levels l on l.id = t.level_id where t.active order by s.id, l.sort, l.id, t.sort, t.id`)
		if err != nil {
			return nil, err
		}
		paths := map[int64]string{}
		for _, row := range rows {
			paths[row.ID] = row.Path
		}

		return paths, nil
	})
	if err != nil {
		return nil, fmt.Errorf("load the subjects' main addresses: %w", err)
	}

	return paths, nil
}
