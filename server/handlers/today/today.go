// Package today is the student's Daily Dose page: today's short set, the streak and XP, shared with the app.
package today

import (
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type dayMark struct {
	Day  string `json:"day"`
	Done bool   `json:"done"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	today := actions.Today(r)

	session, err := model.Query[models.DailySession]().WhereEq("user_id", user.ID).WhereEq("day", today).First(r)
	var dose *models.DailySession
	switch {
	case err == nil:
		dose = &session
	case !db.IsNotFound(err):
		return web.Fail(err)
	}
	answered := 0
	if dose != nil && dose.AttemptID != nil {
		if answered, err = model.Query[models.AttemptAnswer]().WhereEq("attempt_id", *dose.AttemptID).WhereNotNull("option_id").Count(r); err != nil {
			return web.Fail(err)
		}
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
	week, err := lastWeek(r, user.ID, today)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Today", inertia.Props{
		"dose":     dose,
		"answered": answered,
		"count":    cfg.Study.DailyCount,
		"streak":   streak,
		"xp":       xp,
		"week":     week,
		"rules":    cfg.Study,
	})
}

// Store starts or continues today's Daily Dose.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	session, err := actions.Dose(r, user, actions.Today(r))
	if errors.Is(err, actions.ErrNoDose) {
		inertia.Flash(r, "error", "There are no questions for your group yet. · তোমার বিভাগে এখনো প্রশ্ন নেই।")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if session.FinishedAt != nil && session.AttemptID != nil {
		return web.RedirectRoute("attempts.show", "attempt", *session.AttemptID)
	}
	attempt, err := actions.StartDose(r, user, session)
	if errors.Is(err, actions.ErrNoDose) {
		inertia.Flash(r, "error", "Today's questions were taken down. Try practice instead.")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}

func lastWeek(r *web.Request, userID int64, today time.Time) ([]dayMark, error) {
	done, err := db.Select[time.Time](r, `select day from daily_sessions where user_id = ? and finished_at is not null and day > ?`,
		userID, today.AddDate(0, 0, -7))
	if err != nil {
		return nil, err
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
	}

	return marks, nil
}
