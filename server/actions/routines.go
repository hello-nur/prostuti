package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Routine is the group's papers still to come, the next one first. Papers that have started are left out.
func Routine(ctx context.Context, trackSlug string) ([]models.ExamRoutine, error) {
	if trackSlug == "" {
		return []models.ExamRoutine{}, nil
	}

	return model.Query[models.ExamRoutine]().
		WhereIn("track_id", model.Query[models.Track]().WhereEq("slug", trackSlug).Select("id")).
		WhereGt("starts_at", date.Now(ctx)).OrderBy("starts_at").Limit(60).Get(ctx)
}

// CurrentAffairsTopic is a month's current affairs topic with its published question count.
type CurrentAffairsTopic struct {
	TopicID   int64     `json:"topic_id"`
	Name      string    `json:"name"`
	Month     time.Time `json:"month"`
	SubjectID int64     `json:"subject_id"`
	Subject   string    `json:"subject"`
	SubjectBn string    `json:"subject_bn"`
	Questions int       `json:"questions"`
}

// CurrentAffairs lists the monthly current affairs topics of the given subjects, newest month first.
func CurrentAffairs(ctx context.Context, subjectIDs []int64) ([]CurrentAffairsTopic, error) {
	if len(subjectIDs) == 0 {
		return []CurrentAffairsTopic{}, nil
	}

	return db.Select[CurrentAffairsTopic](ctx, `select t.id as topic_id, t.name, t.month, s.id as subject_id, s.name_en as subject, s.name_bn as subject_bn,
			cast(count(q.id) as integer) as questions
		from topics t join chapters c on c.id = t.chapter_id join subjects s on s.id = c.subject_id
		left join questions q on q.topic_id = t.id and q.status = ? and q.type = ? and `+models.VersionSQL("q")+`
		where t.month is not null and s.id = any(cast(? as bigint[]))
		group by t.id, t.name, t.month, s.id, s.name_en, s.name_bn order by t.month desc, s.name_en`, models.Published, models.MCQ, models.StudyVersion(ctx), subjectIDs)
}
