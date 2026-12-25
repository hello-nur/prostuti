package actions

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var (
	ErrExamClosed = errors.New("this exam is not open right now")
	ErrExamEmpty  = errors.New("this exam has no questions yet")
	ErrLateEntry  = errors.New("the time to begin this exam has passed")
	// ErrOtherDevice means the sitting is open on another device; this one must take it over first.
	ErrOtherDevice = errors.New("this exam is open on another device")
)

// DeviceID names the device a request comes from: the app's sign-in token, or the browser's session.
func DeviceID(r *web.Request) string {
	if token := r.BearerToken(); token != "" {
		return "app:" + TokenHash(token)[:32]
	}
	if id, ok := r.Session().Value[string]("exam_device"); ok && id != "" {
		return id
	}
	raw := make([]byte, 16)
	_, _ = crand.Read(raw)
	id := "web:" + hex.EncodeToString(raw)
	r.Session().Put("exam_device", id)

	return id
}

// CheckDevice refuses answers from any device but the one a one-device sitting belongs to.
func CheckDevice(attempt *models.Attempt, device string) error {
	if attempt.DeviceID != nil && *attempt.DeviceID != device && !attempt.IsFinished() {
		return ErrOtherDevice
	}

	return nil
}

// StartExam gives the student their one sitting of an exam, creating it on the first visit. A sitting never runs past
// the exam's end, so a student who starts late gets less time, as in a hall. On a one-device exam, coming back from
// another device returns ErrOtherDevice with the sitting, unless takeOver moves the sitting here and ends the old one.
func StartExam(ctx context.Context, user *models.User, exam *models.Exam, device string, takeOver bool) (*models.Attempt, error) {
	existing, err := model.Query[models.Attempt]().WhereEq("exam_id", exam.ID).WhereEq("user_id", user.ID).First(ctx)
	if err == nil {
		if CheckDevice(&existing, device) == nil {
			return &existing, nil
		}
		if !takeOver {
			return &existing, ErrOtherDevice
		}
		if err := model.Update(ctx, &existing, db.Values{"device_id": device}); err != nil {
			return nil, err
		}

		return &existing, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	now := date.Now(ctx)
	if !exam.IsOpen(now) {
		return nil, ErrExamClosed
	}
	if exam.EntryClosed(now) {
		return nil, ErrLateEntry
	}

	ids, err := model.Query[models.ExamQuestion]().WhereEq("exam_id", exam.ID).OrderBy("position").Pluck[int64](ctx, "question_id")
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrExamEmpty
	}
	if exam.ShuffleQuestions {
		rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	}
	orders := map[int64][]int64{}
	if exam.ShuffleOptions {
		if orders, err = shuffledOptions(ctx, ids); err != nil {
			return nil, err
		}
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
	if exam.OneDevice {
		attempt.DeviceID = &device
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &attempt); err != nil {
			return err
		}

		rows := make([]db.Values, len(ids))
		for i, id := range ids {
			rows[i] = db.Values{"attempt_id": attempt.ID, "question_id": id, "position": i, "option_order": nil}
			if order, ok := orders[id]; ok {
				rows[i]["option_order"] = db.JSON[[]int64]{V: order}
			}
		}

		return db.Table("attempt_answers").Insert(ctx, rows...)
	})
	if err != nil {
		return nil, fmt.Errorf("start exam: %w", err)
	}

	return &attempt, nil
}

// shuffledOptions gives each question's option ids in a fresh random order.
func shuffledOptions(ctx context.Context, questionIDs []int64) (map[int64][]int64, error) {
	options, err := model.Query[models.QuestionOption]().WhereIn("question_id", questionIDs).OrderBy("position").Get(ctx)
	if err != nil {
		return nil, err
	}
	orders := map[int64][]int64{}
	for _, o := range options {
		orders[o.QuestionID] = append(orders[o.QuestionID], o.ID)
	}
	for _, order := range orders {
		rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	}

	return orders, nil
}

// RecordExit counts one time the student left the exam screen during an unfinished exam sitting.
func RecordExit(ctx context.Context, attempt *models.Attempt) error {
	if attempt.ExamID == nil || attempt.IsFinished() {
		return nil
	}
	_, err := db.Exec(ctx, "update attempts set exits = exits + 1 where id = ?", attempt.ID)

	return err
}

// SetExamStatus shows the exam to students or makes it a draft again. A live exam has one notice: publishing posts it
// for the exam's level, or for everyone, and hiding the exam takes it down so it never leads to a missing page.
func SetExamStatus(ctx context.Context, exam *models.Exam, status models.ExamStatus, by *models.User) error {
	if exam.Status == status {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, exam, db.Values{"status": status}); err != nil {
			return err
		}
		if exam.Kind != models.LiveExam {
			return nil
		}
		if status == models.ExamPublished {
			return announceExam(ctx, exam, by)
		}
		notice, err := examNotice(ctx, exam)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}

		return model.Update(ctx, &notice, db.Values{"published_at": nil})
	})
}

func examLink(exam *models.Exam) string { return fmt.Sprintf("/exams/%d", exam.ID) }

func examNotice(ctx context.Context, exam *models.Exam) (models.Notice, error) {
	return model.Query[models.Notice]().WhereEq("link", examLink(exam)).OrderBy("id").First(ctx)
}

func announceExam(ctx context.Context, exam *models.Exam, by *models.User) error {
	var level *string
	if exam.TrackID != nil {
		track, err := model.Query[models.Track]().With("level").Find(ctx, *exam.TrackID)
		if err != nil {
			return err
		}
		if track.Level != nil {
			level = &track.Level.Slug
		}
	}
	body := "A live exam is coming up."
	if exam.StartsAt != nil {
		body = "Live exam on " + exam.StartsAt.In(Dhaka).Format("2 January at 3:04 PM") +
			". Everyone sits it at the same time, and ranks open when it ends."
	}

	now := date.Now(ctx)
	notice, err := examNotice(ctx, exam)
	if err == nil {
		return model.Update(ctx, &notice, db.Values{"title": exam.Title, "body": body, "level": level, "published_at": now})
	}
	if !db.IsNotFound(err) {
		return err
	}
	link := examLink(exam)

	return model.Create(ctx, &models.Notice{Title: exam.Title, Body: body, Link: &link, Level: level, PublishedAt: &now, CreatedBy: &by.ID})
}

// PublishMerit freezes the exam's ranks as they stand and shows them to students. Later changes never move them.
func PublishMerit(ctx context.Context, exam *models.Exam, by *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("exam_merits").WhereEq("exam_id", exam.ID).Delete(ctx); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `insert into exam_merits (exam_id, rank, user_id, name, district, score, correct, wrong, seconds)
			select a.exam_id,
				cast(rank() over (order by a.score desc, a.submitted_at - a.started_at asc) as integer),
				a.user_id, u.name, s.district, a.score, a.correct, a.wrong,
				cast(extract(epoch from (a.submitted_at - a.started_at)) as integer)
			from attempts a
			join users u on u.id = a.user_id
			left join students s on s.user_id = a.user_id
			where a.exam_id = ? and a.submitted_at is not null`, exam.ID)
		if err != nil {
			return err
		}

		return model.Update(ctx, exam, db.Values{"merit_published_at": date.Now(ctx), "merit_published_by": by.ID})
	})
}

// MeritRanks reads a published merit list, nationwide or within one district, with the user's own line.
// Within a district the ranks are counted again among that district's students.
func MeritRanks(ctx context.Context, examID int64, district string, userID int64, top int) ([]RankRow, *RankRow, error) {
	query := `with ranked as (
		select user_id, name, district, score, correct, wrong, seconds,
			case when ? = '' then rank
				else cast(rank() over (order by score desc, seconds asc) as integer) end as rank
		from exam_merits
		where exam_id = ? and (? = '' or district = ?)
	)
	select rank, coalesce(user_id, 0) as user_id, name, district, score, correct, wrong, seconds from ranked
	where rank <= ? or user_id = ? order by rank, name`

	rows, err := db.Select[RankRow](ctx, query, district, examID, district, district, top, userID)
	if err != nil {
		return nil, nil, err
	}

	return splitMine(rows, userID, top)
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

// Ranks reads an exam's leaderboard: the published, frozen merit list of a live exam, or a mock exam's ranks as they stand.
func Ranks(ctx context.Context, exam *models.Exam, district string, userID int64, top int) ([]RankRow, *RankRow, error) {
	if exam.Kind == models.LiveExam {
		return MeritRanks(ctx, exam.ID, district, userID, top)
	}

	return ExamRanks(ctx, exam.ID, district, userID, top)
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
