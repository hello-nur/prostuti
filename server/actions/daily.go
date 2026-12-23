package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// Today is the Bangladesh date, as the date columns store it (midnight UTC), which is how every streak day is counted.
func Today(ctx context.Context) time.Time {
	return DayOf(date.Now(ctx))
}

// DayOf is the Bangladesh date of a moment.
func DayOf(t time.Time) time.Time {
	local := t.In(Dhaka)

	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

// ParseDay reads a date such as 2026-12-18.
func ParseDay(s string) (time.Time, error) {
	return time.Parse(time.DateOnly, s)
}

// AwardXP gives points once for each kind and ref, so retries and syncs never pay twice.
func AwardXP(ctx context.Context, userID int64, kind, ref string, points int, day time.Time) error {
	if points <= 0 {
		return nil
	}
	_, err := db.Table("xp_events").InsertOrIgnore(ctx, db.Values{
		"user_id": userID, "kind": kind, "ref": ref, "points": points, "day": day, "created_at": date.Now(ctx),
	})
	if err != nil {
		return fmt.Errorf("award xp: %w", err)
	}
	if _, err := JoinLeague(ctx, userID); err != nil {
		return fmt.Errorf("join league: %w", err)
	}

	return nil
}

type XP struct {
	Total int `json:"total"`
	Today int `json:"today"`
	Week  int `json:"week"`
}

func XPOf(ctx context.Context, userID int64) (XP, error) {
	today := Today(ctx)
	rows, err := db.Select[XP](ctx, `select cast(coalesce(sum(points), 0) as integer) as total,
		cast(coalesce(sum(points) filter (where day = ?), 0) as integer) as today,
		cast(coalesce(sum(points) filter (where day > ?), 0) as integer) as week
		from xp_events where user_id = ?`, today, today.AddDate(0, 0, -7), userID)
	if err != nil {
		return XP{}, fmt.Errorf("load xp: %w", err)
	}

	return rows[0], nil
}

// StreakState is a student's streak as they see it today: a run that a missed day broke shows as zero.
type StreakState struct {
	Current      int     `json:"current"`
	Best         int     `json:"best"`
	Freezes      int     `json:"freezes"`
	LastActiveOn *string `json:"last_active_on"`
	DoneToday    bool    `json:"done_today"`
}

func StreakOf(ctx context.Context, userID int64) (StreakState, error) {
	s, err := model.Query[models.Streak]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return StreakState{}, nil
	}
	if err != nil {
		return StreakState{}, err
	}

	return LiveStreak(s, Today(ctx)), nil
}

// LiveStreak is the streak as of today: zero once more days were missed than freezes cover.
func LiveStreak(s models.Streak, today time.Time) StreakState {
	state := StreakState{Current: s.Current, Best: s.Best, Freezes: s.Freezes}
	if s.LastActiveOn == nil {
		state.Current = 0
		return state
	}
	last := s.LastActiveOn.Format(time.DateOnly)
	state.LastActiveOn = &last
	missed := daysBetween(*s.LastActiveOn, today) - 1
	state.DoneToday = missed == -1
	if missed > s.Freezes {
		state.Current = 0
	}

	return state
}

func daysBetween(a, b time.Time) int {
	return int(math.Round(b.Sub(a).Hours() / 24))
}

// RecordActiveDay grows the streak for a day with a finished Daily Dose. Freezes cover missed days in between; a run of
// FreezeAfter days earns a new freeze, up to MaxFreezes.
func RecordActiveDay(ctx context.Context, userID int64, day time.Time) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	rules := cfg.Study

	return db.Transaction(ctx, func(ctx context.Context) error {
		s, err := model.Query[models.Streak]().WhereEq("user_id", userID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			s = models.Streak{UserID: userID}
			err = model.Create(ctx, &s)
		}
		if err != nil {
			return err
		}
		if s.LastActiveOn != nil && !day.After(*s.LastActiveOn) {
			return nil
		}

		current, freezes := 1, s.Freezes
		if s.LastActiveOn != nil {
			missed := daysBetween(*s.LastActiveOn, day) - 1
			if missed <= freezes {
				current, freezes = s.Current+1, freezes-missed
			}
		}
		if rules.FreezeAfter > 0 && current%rules.FreezeAfter == 0 && freezes < rules.MaxFreezes {
			freezes++
		}

		return model.Update(ctx, &s, db.Values{
			"current": current, "best": max(s.Best, current), "freezes": freezes, "last_active_on": day,
		})
	})
}

// RestoreStreak sets a student's streak back, for support staff when it was lost by a fault; it counts as alive today.
func RestoreStreak(ctx context.Context, userID int64, current int) error {
	yesterday := Today(ctx).AddDate(0, 0, -1)
	s, err := model.Query[models.Streak]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		s = models.Streak{UserID: userID}
		if err := model.Create(ctx, &s); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	return model.Update(ctx, &s, db.Values{"current": current, "best": max(s.Best, current), "last_active_on": yesterday})
}

// ErrNoDose means the student's group has no published questions to make a Daily Dose from.
var ErrNoDose = errors.New("there are no questions for a Daily Dose in your group yet")

// Dose returns the student's Daily Dose for the day, putting it together the first time it is asked for.
func Dose(ctx context.Context, user *models.User, day time.Time) (*models.DailySession, error) {
	session, err := model.Query[models.DailySession]().WhereEq("user_id", user.ID).WhereEq("day", day).First(ctx)
	if err == nil {
		return &session, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	ids, err := composeDose(ctx, user, cfg.Study)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrNoDose
	}

	session = models.DailySession{UserID: user.ID, Day: day, QuestionIDs: db.JSON[[]int64]{V: ids}}
	if _, err := db.Table("daily_sessions").InsertOrIgnore(ctx, db.Values{
		"user_id": user.ID, "day": day, "question_ids": session.QuestionIDs, "created_at": date.Now(ctx), "updated_at": date.Now(ctx),
	}); err != nil {
		return nil, err
	}
	session, err = model.Query[models.DailySession]().WhereEq("user_id", user.ID).WhereEq("day", day).First(ctx)

	return &session, err
}

// composeDose picks due review questions first, then questions from the next chapters the student has not mastered,
// then one mixed question from the whole group. In a group with adaptive picking on, new questions are the ones just
// above the student's measured ability in their subject.
func composeDose(ctx context.Context, user *models.User, rules settings.Study) ([]int64, error) {
	n := max(rules.DailyCount, 1)
	subjects, err := db.Select[int64](ctx, `select st.subject_id from subject_track st join tracks t on t.id = st.track_id
		where t.slug = ? order by st.sort`, user.TrackSlug())
	if err != nil {
		return nil, err
	}
	if len(subjects) == 0 {
		return nil, nil
	}
	pick, err := dosePicker(ctx, user)
	if err != nil {
		return nil, err
	}

	reviewMax := int(math.Ceil(float64(n) * float64(rules.ReviewShare) / 100))
	ids, err := DueReviews(ctx, user.ID, min(reviewMax, n-1))
	if err != nil {
		return nil, err
	}

	chapters, err := NextChapters(ctx, user.ID, subjects)
	if err != nil {
		return nil, err
	}
	for _, chapter := range chapters {
		if len(ids) >= n-1 {
			break
		}
		picked := ids
		more, err := pick(func() *model.Builder[models.Question] {
			return PublishedMCQs().WhereEq("chapter_id", chapter).WhereNotIn("id", nonEmpty(picked))
		}, n-1-len(ids), chapterSubject(ctx, chapter))
		if err != nil {
			return nil, err
		}
		ids = append(ids, more...)
	}

	picked := ids
	mixed, err := pick(func() *model.Builder[models.Question] {
		return PublishedMCQs().WhereIn("subject_id", subjects).WhereNotIn("id", nonEmpty(picked))
	}, n-len(ids), 0)
	if err != nil {
		return nil, err
	}

	return append(ids, mixed...), nil
}

// dosePicker returns how the Daily Dose picks new questions: at random, or near the student's ability in the subject
// when the group has adaptive picking on and the student has an estimate there.
func dosePicker(ctx context.Context, user *models.User) (func(base func() *model.Builder[models.Question], count int, subject int64) ([]int64, error), error) {
	random := func(base func() *model.Builder[models.Question], count int, _ int64) ([]int64, error) {
		return pickFresh(ctx, user, user.Version(), base(), count)
	}
	adaptive, err := db.Table("tracks").WhereEq("slug", user.TrackSlug()).WhereEq("adaptive", true).Exists(ctx)
	if err != nil || !adaptive {
		return random, err
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	abilities, err := Abilities(ctx, user.ID)
	if err != nil || len(abilities) == 0 {
		return random, err
	}
	overall := 0.0
	for _, theta := range abilities {
		overall += theta
	}
	overall /= float64(len(abilities))

	return func(base func() *model.Builder[models.Question], count int, subject int64) ([]int64, error) {
		theta, ok := abilities[subject]
		if !ok {
			theta = overall
		}

		return pickNear(ctx, user, base, count, theta+cfg.Adaptive.Above)
	}, nil
}

// chapterSubject is the chapter's subject, or 0 when it cannot be read.
func chapterSubject(ctx context.Context, chapter int64) int64 {
	id, err := db.Table("chapters").WhereEq("id", chapter).Value[int64](ctx, "subject_id")
	if err != nil {
		return 0
	}

	return id
}

// nonEmpty keeps a WhereNotIn valid when nothing is picked yet.
func nonEmpty(ids []int64) []int64 {
	if len(ids) == 0 {
		return []int64{0}
	}

	return ids
}

// NextChapters lists the chapters of the subjects in syllabus order, leaving out those the student is already Strong in
// or has Mastered.
func NextChapters(ctx context.Context, userID int64, subjectIDs []int64) ([]int64, error) {
	return db.Select[int64](ctx, `select c.id from chapters c
		join unnest(cast(? as bigint[])) with ordinality as s(id, place) on s.id = c.subject_id
		left join mastery m on m.chapter_id = c.id and m.user_id = ? and m.topic_id is null
		where coalesce(m.level, 0) < ?
		order by s.place, c.number`, subjectIDs, userID, models.Strong)
}

// StartDose opens the attempt that answers a Daily Dose, or returns the one already open.
func StartDose(ctx context.Context, user *models.User, session *models.DailySession) (*models.Attempt, error) {
	if session.AttemptID != nil {
		attempt, err := model.Find[models.Attempt](ctx, *session.AttemptID)
		return &attempt, err
	}

	ids := session.QuestionIDs.V
	// Questions hidden since the set was made are left out rather than shown.
	live, err := PublishedMCQs().WhereIn("id", nonEmpty(ids)).Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}
	ids = slices.DeleteFunc(slices.Clone(ids), func(id int64) bool { return !slices.Contains(live, id) })
	if len(ids) == 0 {
		return nil, ErrNoDose
	}

	attempt := models.Attempt{
		UserID: user.ID, Mode: models.Daily, Title: "Daily Dose " + session.Day.Format("2 Jan"),
		Settings:  db.JSON[models.AttemptSettings]{V: models.AttemptSettings{Count: len(ids)}},
		StartedAt: date.Now(ctx), Total: len(ids),
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := createAttempt(ctx, &attempt, ids); err != nil {
			return err
		}
		return model.Update(ctx, session, db.Values{"attempt_id": attempt.ID})
	})
	if err != nil {
		return nil, fmt.Errorf("start daily dose: %w", err)
	}

	return &attempt, nil
}

// afterAnswer pays XP for an answer that counts at once, and finishes a Daily Dose when its last question is answered.
func afterAnswer(ctx context.Context, attempt *models.Attempt, answer *models.AttemptAnswer, correct bool) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	day := Today(ctx)
	if correct {
		if err := AwardXP(ctx, attempt.UserID, models.XPCorrect, "answer:"+strconv.FormatInt(answer.ID, 10), cfg.Study.XPCorrect, day); err != nil {
			return err
		}
	}
	if _, err := Reviewed(ctx, attempt.UserID, answer.QuestionID, correct, day); err != nil {
		return err
	}
	chapter, err := db.Select[int64](ctx, `select chapter_id from questions where id = ?`, answer.QuestionID)
	if err != nil {
		return err
	}
	if err := RefreshMastery(ctx, attempt.UserID, chapter); err != nil {
		return err
	}
	if _, err := CheckQuests(ctx, attempt.UserID); err != nil {
		return err
	}
	if attempt.Mode != models.Daily && attempt.Mode != models.ChallengeMode {
		return nil
	}

	left, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereNull("option_id").Count(ctx)
	if err != nil || left > 0 {
		return err
	}
	if attempt.Mode == models.ChallengeMode {
		return Submit(ctx, attempt)
	}

	return finishDose(ctx, attempt)
}

// finishDose closes a Daily Dose: the attempt is submitted, the day's points paid and the streak grows.
func finishDose(ctx context.Context, attempt *models.Attempt) error {
	session, err := model.Query[models.DailySession]().WhereEq("attempt_id", attempt.ID).First(ctx)
	if err != nil {
		return err
	}
	if session.FinishedAt != nil {
		return nil
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if err := Submit(ctx, attempt); err != nil {
		return err
	}
	if err := model.Update(ctx, &session, db.Values{"finished_at": date.Now(ctx)}); err != nil {
		return err
	}
	if err := AwardXP(ctx, attempt.UserID, models.XPDaily, "day:"+session.Day.Format(time.DateOnly), cfg.Study.XPDaily, session.Day); err != nil {
		return err
	}

	if err := RecordActiveDay(ctx, attempt.UserID, session.Day); err != nil {
		return err
	}
	_, err = CheckQuests(ctx, attempt.UserID)

	return err
}

// afterSubmit pays XP for a finished mock or exam, whose answers count only once it is submitted.
func afterSubmit(ctx context.Context, attempt *models.Attempt) error {
	if attempt.RevealsAtOnce() {
		return nil
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	day := Today(ctx)
	ref := "attempt:" + strconv.FormatInt(attempt.ID, 10)
	if err := reviewAttempt(ctx, attempt); err != nil {
		return err
	}
	if attempt.Mode == models.Placement {
		return place(ctx, attempt)
	}
	if err := RefreshAttemptMastery(ctx, attempt.ID, attempt.UserID); err != nil {
		return err
	}
	if err := AwardXP(ctx, attempt.UserID, models.XPCorrect, ref, attempt.Correct*cfg.Study.XPCorrect, day); err != nil {
		return err
	}
	if attempt.Mode != models.Mock {
		return nil
	}

	return AwardXP(ctx, attempt.UserID, models.XPMock, ref, cfg.Study.XPMock, day)
}

// AppDay is what the app counted for one day while it may have been offline.
type AppDay struct {
	Day      string `json:"day"`
	Answered int    `json:"answered"`
	Correct  int    `json:"correct"`
}

// MergeAppDays tops each day's XP up to what the app's count of right answers is worth, when that is more than the server
// counted for the day: the higher value wins.
func MergeAppDays(ctx context.Context, userID int64, days []AppDay) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	today := Today(ctx)
	for _, d := range days {
		day, err := ParseDay(d.Day)
		points := min(d.Correct, d.Answered, 2000) * cfg.Study.XPCorrect
		if err != nil || day.After(today) || day.Before(today.AddDate(0, 0, -60)) || points <= 0 {
			continue
		}
		have, err := db.Select[int](ctx, `select cast(coalesce(sum(points), 0) as integer) from xp_events
			where user_id = ? and day = ? and kind = ?`, userID, day, models.XPCorrect)
		if err != nil {
			return err
		}
		extra := points - have[0]
		if extra <= 0 {
			continue
		}
		// A later, lower count from another phone never takes points back.
		_, err = db.Exec(ctx, `insert into xp_events (user_id, kind, ref, points, day, created_at) values (?, ?, ?, ?, ?, ?)
			on conflict (user_id, kind, ref) do update set points = greatest(xp_events.points, excluded.points)`,
			userID, models.XPApp, "app:"+d.Day, extra, day, date.Now(ctx))
		if err != nil {
			return err
		}
	}

	return nil
}

// RecordDoseAnswers stores answers to a Daily Dose that the app collected, online or offline, by option position.
func RecordDoseAnswers(ctx context.Context, user *models.User, day time.Time, answers []DoseAnswer) (*models.DailySession, error) {
	session, err := model.Query[models.DailySession]().WhereEq("user_id", user.ID).WhereEq("day", day).First(ctx)
	if err != nil {
		return nil, err
	}
	attempt, err := StartDose(ctx, user, &session)
	if err != nil {
		return nil, err
	}
	for _, a := range answers {
		option, err := model.Query[models.QuestionOption]().WhereEq("question_id", a.QuestionID).OrderBy("position").Offset(a.Choice).First(ctx)
		if db.IsNotFound(err) || a.Choice < 0 {
			continue
		}
		if err != nil {
			return nil, err
		}
		_, err = Answer(ctx, attempt, a.QuestionID, option.ID)
		if errors.Is(err, ErrAlreadyGiven) || errors.Is(err, ErrFinished) || db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	session, err = model.Find[models.DailySession](ctx, session.ID)

	return &session, err
}

// DoseAnswer is the app's answer to one Daily Dose question: the option's position, from 0.
type DoseAnswer struct {
	QuestionID int64 `json:"question_id"`
	Choice     int   `json:"choice"`
}
