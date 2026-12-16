package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrExamClosed = errors.New("this exam is not open right now")
	ErrExamEmpty  = errors.New("this exam has no questions yet")
)

// StartExam gives the student their one sitting of an exam, creating it on the first visit. A sitting never runs past
// the exam's end, so a student who starts late gets less time, as in a hall.
func StartExam(ctx context.Context, user *models.User, exam *models.Exam) (*models.Attempt, error) {
	existing, err := model.Query[models.Attempt]().WhereEq("exam_id", exam.ID).WhereEq("user_id", user.ID).First(ctx)
	if err == nil {
		return &existing, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	now := date.Now(ctx)
	if !exam.IsOpen(now) {
		return nil, ErrExamClosed
	}

	ids, err := model.Query[models.ExamQuestion]().WhereEq("exam_id", exam.ID).OrderBy("position").Pluck[int64](ctx, "question_id")
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrExamEmpty
	}

	deadline := now.Add(time.Duration(exam.DurationMinutes) * time.Minute)
	if exam.EndsAt != nil && exam.EndsAt.Before(deadline) {
		deadline = *exam.EndsAt
	}
	seconds := int(deadline.Sub(now).Seconds())

	attempt := models.Attempt{
		UserID:          user.ID,
		Mode:            models.ExamMode,
		Title:           exam.Title,
		TrackID:         exam.TrackID,
		ExamID:          &exam.ID,
		Settings:        db.JSON[models.AttemptSettings]{V: models.AttemptSettings{Count: len(ids)}},
		NegativeMark:    exam.NegativeMark,
		StartedAt:       now,
		DurationSeconds: &seconds,
		DeadlineAt:      &deadline,
		Total:           len(ids),
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &attempt); err != nil {
			return err
		}

		rows := make([]db.Values, len(ids))
		for i, id := range ids {
			rows[i] = db.Values{"attempt_id": attempt.ID, "question_id": id, "position": i}
		}

		return db.Table("attempt_answers").Insert(ctx, rows...)
	})
	if err != nil {
		return nil, fmt.Errorf("start exam: %w", err)
	}

	return &attempt, nil
}

// SetExamQuestions replaces the exam's questions with ids, in that order.
func SetExamQuestions(ctx context.Context, exam *models.Exam, ids []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("exam_questions").WhereEq("exam_id", exam.ID).Delete(ctx); err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}

		rows := make([]db.Values, 0, len(ids))
		seen := map[int64]bool{}
		for _, id := range ids {
			if seen[id] {
				continue
			}
			seen[id] = true
			rows = append(rows, db.Values{"exam_id": exam.ID, "question_id": id, "position": len(rows)})
		}

		return db.Table("exam_questions").Insert(ctx, rows...)
	})
}

// PickExamQuestions chooses count random published MCQs from the chapters (or, without chapters, the subjects),
// optionally at one difficulty, leaving out questions the exam already has.
func PickExamQuestions(ctx context.Context, exam *models.Exam, subjectIDs, chapterIDs []int64, difficulty, count int) ([]int64, error) {
	q := model.Query[models.Question]().WhereEq("status", models.Published).WhereEq("type", models.MCQ)
	switch {
	case len(chapterIDs) > 0:
		q = q.WhereIn("chapter_id", chapterIDs)
	case len(subjectIDs) > 0:
		q = q.WhereIn("subject_id", subjectIDs)
	default:
		return nil, nil
	}
	if difficulty > 0 {
		q = q.WhereEq("difficulty", difficulty)
	}
	have := db.Table("exam_questions").WhereEq("exam_id", exam.ID).Select("question_id")

	return q.WhereNotIn("id", have).InRandomOrder().Limit(count).Pluck[int64](ctx, "id")
}

// RankRow is one line of a leaderboard.
type RankRow struct {
	Rank     int     `json:"rank" db:"rank"`
	UserID   int64   `json:"user_id" db:"user_id"`
	Name     string  `json:"name" db:"name"`
	District *string `json:"district" db:"district"`
	Score    float64 `json:"score" db:"score"`
	Correct  int     `json:"correct" db:"correct"`
	Wrong    int     `json:"wrong" db:"wrong"`
	Seconds  int     `json:"seconds" db:"seconds"`
}

// ExamRanks ranks every finished sitting of an exam by score, then by time taken, nationwide or within one district.
// It returns the top rows and the given user's own row, which may be outside the top.
func ExamRanks(ctx context.Context, examID int64, district string, userID int64, top int) ([]RankRow, *RankRow, error) {
	query := `with ranked as (
		select a.user_id, u.name, s.district, a.score, a.correct, a.wrong,
			cast(extract(epoch from (a.submitted_at - a.started_at)) as integer) as seconds,
			cast(rank() over (order by a.score desc, a.submitted_at - a.started_at asc) as integer) as rank
		from attempts a
		join users u on u.id = a.user_id
		left join students s on s.user_id = a.user_id
		where a.exam_id = ? and a.submitted_at is not null and (? = '' or s.district = ?)
	)
	select rank, user_id, name, district, score, correct, wrong, seconds from ranked
	where rank <= ? or user_id = ? order by rank, name`

	rows, err := db.Select[RankRow](ctx, query, examID, district, district, top, userID)
	if err != nil {
		return nil, nil, err
	}

	return splitMine(rows, userID, top)
}

// WeeklyRanks ranks students of one group by correct answers since Saturday, the start of the Bangladeshi week.
func WeeklyRanks(ctx context.Context, track, district string, userID int64, top int) ([]RankRow, *RankRow, error) {
	query := `with week as (
		select a.user_id,
			count(*) filter (where aa.is_correct) as correct,
			count(*) filter (where aa.is_correct = false) as wrong
		from attempt_answers aa
		join attempts a on a.id = aa.attempt_id
		where aa.answered_at >= ?
		group by a.user_id
	), ranked as (
		select w.user_id, u.name, s.district, cast(w.correct as double precision) as score,
			cast(w.correct as integer) as correct, cast(w.wrong as integer) as wrong, 0 as seconds,
			cast(rank() over (order by w.correct desc, w.wrong asc) as integer) as rank
		from week w
		join users u on u.id = w.user_id
		join students s on s.user_id = w.user_id
		where s.track = ? and u.role = ? and (? = '' or s.district = ?)
	)
	select rank, user_id, name, district, score, correct, wrong, seconds from ranked
	where rank <= ? or user_id = ? order by rank, name`

	rows, err := db.Select[RankRow](ctx, query, WeekStart(date.Now(ctx)), track, models.StudentRole, district, district, top, userID)
	if err != nil {
		return nil, nil, err
	}

	return splitMine(rows, userID, top)
}

// Dhaka is Bangladesh time, which has no daylight saving.
var Dhaka = time.FixedZone("Asia/Dhaka", 6*60*60)

// WeekStart is the most recent Saturday midnight in Bangladesh.
func WeekStart(now time.Time) time.Time {
	local := date.StartOfDay(now.In(Dhaka))
	back := (int(local.Weekday()) - int(time.Saturday) + 7) % 7

	return local.AddDate(0, 0, -back)
}

func splitMine(rows []RankRow, userID int64, top int) ([]RankRow, *RankRow, error) {
	var mine *RankRow
	out := make([]RankRow, 0, len(rows))
	for _, r := range rows {
		if r.UserID == userID {
			row := r
			mine = &row
		}
		if r.Rank <= top {
			out = append(out, r)
		}
	}

	return out, mine, nil
}
