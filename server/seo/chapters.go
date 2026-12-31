package seo

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"

	"app/models"
)

// Chapter is a chapter with published questions that visitors see.
type Chapter struct {
	SubjectID int64     `db:"subject_id" json:"subject_id"`
	Number    int       `db:"number" json:"number"`
	Questions int       `db:"questions" json:"questions"`
	Changed   time.Time `db:"changed" json:"changed"`
}

// Chapters reads every question that visitors see, so its answer is kept for an hour.
func Chapters(ctx context.Context) ([]Chapter, error) {
	return cache.Remember(ctx, "seo:chapters", time.Hour, func(ctx context.Context) ([]Chapter, error) {
		return db.Select[Chapter](ctx, `select c.subject_id, c.number, cast(count(*) as integer) as questions, max(q.updated_at) as changed
			from questions q join chapters c on c.id = q.chapter_id
			where q.status = ? and q.type = ? and `+models.VersionSQL("q")+` group by c.id order by c.subject_id, c.number`,
			models.Published, models.MCQ, models.BanglaVersion)
	})
}
