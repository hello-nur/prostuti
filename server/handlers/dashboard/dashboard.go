package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/handlers/exams"
	"app/models"
)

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

	doseStarted, err := model.Query[models.DailySession]().
		WhereEq("user_id", user.ID).WhereEq("day", actions.Today(r)).WhereNotNull("attempt_id").Exists(r)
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

	return inertia.Render("Dashboard", inertia.Props{
		"routine":      routine,
		"due":          len(due),
		"streak":       streak,
		"dose_started": doseStarted,
		"xp":           xp,
		"live":         live,
		"track":        track,
		"subjects":     subjects,
		"recent":       recent,
		"stats":        stats,
	})
}
