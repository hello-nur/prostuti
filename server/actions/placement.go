package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNoPlacement means the student's group has no published questions to place them with yet.
var ErrNoPlacement = errors.New("there are no questions for a placement test in your group yet")

// StartPlacement opens a timed placement test for the student's group: one question from each chapter in turn, the first
// chapter of every subject before the second of any, middling difficulty first.
func StartPlacement(ctx context.Context, user *models.User) (*models.Attempt, error) {
	track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(ctx)
	if err != nil {
		return nil, err
	}
	ids, err := db.Select[int64](ctx, `select id from (
			select distinct on (q.chapter_id) q.id, c.number, st.sort
			from questions q join chapters c on c.id = q.chapter_id join subject_track st on st.subject_id = q.subject_id
			where st.track_id = ? and q.status = ? and q.type = ? and q.difficulty between 1 and 5
				and `+models.VersionSQL("q")+`
			order by q.chapter_id, abs(q.difficulty - 3), random()
		) one
		order by row_number() over (partition by sort order by number), sort
		limit ?`, track.ID, models.Published, models.MCQ, user.Version(), max(track.PlacementCount, 1))
	if err != nil {
		return nil, fmt.Errorf("pick placement questions: %w", err)
	}
	if len(ids) == 0 {
		return nil, ErrNoPlacement
	}

	now := date.Now(ctx)
	seconds := max(track.PlacementMinutes, 1) * 60
	deadline := now.Add(time.Duration(seconds) * time.Second)
	attempt := models.Attempt{
		UserID: user.ID, Mode: models.Placement, Title: "Placement test", TrackID: &track.ID,
		Settings:  db.JSON[models.AttemptSettings]{V: models.AttemptSettings{Count: len(ids)}},
		StartedAt: now, Total: len(ids), DurationSeconds: &seconds, DeadlineAt: &deadline,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		return createAttempt(ctx, &attempt, ids)
	})
	if err != nil {
		return nil, fmt.Errorf("start placement: %w", err)
	}

	return &attempt, nil
}

// place sets the first levels from a submitted placement test: a chapter answered all right starts as Strong, so the
// Daily Dose moves past it; any other chapter it touched starts as Started. Chapters with more practice than the test
// keep the level that practice earned. No XP is paid for placed levels.
func place(ctx context.Context, attempt *models.Attempt) error {
	type result struct {
		ChapterID int64 `db:"chapter_id"`
		Answered  int   `db:"answered"`
		Correct   int   `db:"correct"`
	}
	results, err := db.Select[result](ctx, `select q.chapter_id, cast(count(*) as integer) as answered,
			cast(count(*) filter (where aa.is_correct) as integer) as correct
		from attempt_answers aa join questions q on q.id = aa.question_id
		where aa.attempt_id = ? and aa.option_id is not null group by q.chapter_id`, attempt.ID)
	if err != nil {
		return err
	}
	today, now := Today(ctx), date.Now(ctx)
	for _, r := range results {
		level := models.Started
		if r.Correct == r.Answered {
			level = models.Strong
		}
		accuracy := math.Round(float64(r.Correct)/float64(r.Answered)*1000) / 10
		_, err := db.Exec(ctx, `insert into mastery (user_id, chapter_id, topic_id, answered, correct, accuracy, score, days, level, last_on, created_at, updated_at)
			values (?, ?, null, ?, ?, ?, ?, 1, ?, ?, ?, ?)
			on conflict (user_id, chapter_id, topic_id) do update set level = excluded.level, score = excluded.score,
				accuracy = excluded.accuracy, last_on = excluded.last_on, updated_at = excluded.updated_at
			where mastery.answered <= excluded.answered`,
			attempt.UserID, r.ChapterID, r.Answered, r.Correct, accuracy, accuracy, level, today, now, now)
		if err != nil {
			return fmt.Errorf("place mastery: %w", err)
		}
	}

	return nil
}
