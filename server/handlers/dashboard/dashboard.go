package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/handlers/exams"
	"app/lang"
	"app/models"
	"app/portal"
	"app/settings"
)

type doseState struct {
	Total     int    `json:"total"`
	Answered  int64  `json:"answered"`
	Started   bool   `json:"started"`
	Finished  bool   `json:"finished"`
	AttemptID *int64 `json:"attempt_id"`
}

type dayMark struct {
	Day    string `json:"day"`
	Done   bool   `json:"done"`
	Frozen bool   `json:"frozen"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	track, subjects, err := catalog.TrackSubjects(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}

	recent, err := model.Query[models.Attempt]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stats, err := catalog.StudentStats(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	// The next live exam that has not ended: the one to tell the student about first.
	var live *models.Exam
	next, err := exams.Visible(r, user).WhereEq("kind", models.LiveExam).
		WhereGt("ends_at", date.Now(r)).OrderBy("starts_at").First(r)
	switch {
	case err == nil:
		live = &next
	case !db.IsNotFound(err):
		return web.Fail(err)
	}

	streak, err := actions.StreakOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	xp, err := actions.XPOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	today := actions.Today(r)
	dose, err := doseOf(r, user.ID, today, cfg.Study.DailyCount)
	if err != nil {
		return web.Fail(err)
	}
	week, err := lastWeek(r, user.ID, today, streak)
	if err != nil {
		return web.Fail(err)
	}
	unfinished, err := unfinishedTest(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	guide, err := portal.GuideOf(r, user, cfg.Portal)
	if err != nil {
		return web.Fail(err)
	}
	mastery, err := actions.MasteryBySubject(r, user)
	if err != nil {
		return web.Fail(err)
	}

	due, err := actions.DueReviews(r, user.ID, 200)
	if err != nil {
		return web.Fail(err)
	}

	routine, err := actions.Routine(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}

	exam, err := actions.NextFollowedExam(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	race, err := actions.HomeRace(r, user, cfg)
	if err != nil {
		return web.Fail(err)
	}

	titles := make([]*string, 0, len(recent)+1)
	for i := range recent {
		titles = append(titles, &recent[i].Title)
	}
	if unfinished != nil {
		titles = append(titles, &unfinished.Title)
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), titles...); err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"race":       race,
		"exam":       exam,
		"today":      today.Format(time.DateOnly),
		"routine":    routine,
		"due":        len(due),
		"streak":     streak,
		"dose":       dose,
		"week":       week,
		"rules":      cfg.Study,
		"unfinished": unfinished,
		"guide":      nil,
		// Without a confirmed email, a forgotten password locks the student out.
		"addEmail": cfg.EmailReset && !cfg.SMSOn() && user.EmailVerifiedAt == nil && user.HasPassword() && !user.IsStaff(),
		"mastery":  mastery,
		"xp":       xp,
		"live":     live,
		"track":    track,
		"subjects": subjects,
		"recent":   recent,
		"stats":    stats,
	}
	// An empty list would still draw the checklist's card, so it is null unless there are steps to show.
	if len(guide) > 0 {
		props["guide"] = guide
	}

	return inertia.Render("Dashboard", props)
}

// doseOf tells how far the student is with the day's Daily Dose; before it is made, total is the usual size.
func doseOf(r *web.Request, userID int64, today time.Time, count int) (doseState, error) {
	state := doseState{Total: count}
	session, err := model.Query[models.DailySession]().WhereEq("user_id", userID).WhereEq("day", today).First(r)
	if db.IsNotFound(err) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	state.Total = len(session.QuestionIDs.V)
	state.Finished = session.FinishedAt != nil
	if session.AttemptID == nil {
		return state, nil
	}
	state.Started = true
	state.AttemptID = session.AttemptID
	answered, err := model.Query[models.AttemptAnswer]().
		WhereEq("attempt_id", *session.AttemptID).WhereNotNull("option_id").Count(r)
	state.Answered = int64(answered)

	return state, err
}

// unfinishedTest is the newest test of the last week the student can still go on with, or nil. The Daily Dose has its
// own card.
func unfinishedTest(r *web.Request, userID int64) (*models.Attempt, error) {
	now := date.Now(r)
	attempt, err := model.Query[models.Attempt]().
		WhereEq("user_id", userID).
		WhereNe("mode", models.Daily).
		WhereNull("submitted_at").
		WhereGt("started_at", now.AddDate(0, 0, -7)).
		WhereGroup(func(q *model.Builder[models.Attempt]) *model.Builder[models.Attempt] {
			return q.WhereNull("deadline_at").OrWhereGt("deadline_at", now)
		}).
		WhereGroup(func(q *model.Builder[models.Attempt]) *model.Builder[models.Attempt] {
			return q.WhereNull("ai_status").OrWhereEq("ai_status", models.AIReady)
		}).
		Latest("started_at").
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &attempt, nil
}

func lastWeek(r *web.Request, userID int64, today time.Time, streak actions.StreakState) ([]dayMark, error) {
	done, err := db.Select[time.Time](r, `select day from daily_sessions where user_id = ? and finished_at is not null and day > ?`,
		userID, today.AddDate(0, 0, -7))
	if err != nil {
		return nil, err
	}

	// A missed day inside a streak that is still alive was saved by a freeze: the run's days are its last Current
	// finished days, so every missed day after the first of them, up to yesterday, is covered.
	var runStart time.Time
	if streak.Current > 0 && streak.LastActiveOn != nil {
		run, err := db.Select[time.Time](r, `select day from daily_sessions where user_id = ? and finished_at is not null
			order by day desc limit ?`, userID, streak.Current)
		if err != nil {
			return nil, err
		}
		if len(run) > 0 {
			runStart = run[len(run)-1]
		}
	}

	marks := make([]dayMark, 7)
	for i := range marks {
		day := today.AddDate(0, 0, i-6)
		marks[i] = dayMark{Day: day.Format(time.DateOnly)}
		for _, d := range done {
			if d.Equal(day) {
				marks[i].Done = true
			}
		}
		marks[i].Frozen = !marks[i].Done && !runStart.IsZero() && day.After(runStart) && day.Before(today)
	}

	return marks, nil
}
