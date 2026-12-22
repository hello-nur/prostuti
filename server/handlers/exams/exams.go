// Package exams shows students the exams built for their group: live exams at a fixed time and ready-made mock exams.
package exams

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profile"
	"app/models"
)

type listedExam struct {
	models.Exam
	State    string          `json:"state"`
	Sitting  *models.Attempt `json:"sitting"`
	Eligible bool            `json:"eligible"`
}

// Published returns every exam students may browse.
func Published(r *web.Request) *model.Builder[models.Exam] {
	return model.Query[models.Exam]().WhereEq("status", models.ExamPublished)
}

// Visible returns the published exams a student may enter.
func Visible(r *web.Request, user *models.User) *model.Builder[models.Exam] {
	q := Published(r)
	if user.Role != models.StudentRole {
		return q
	}

	return q.WhereGroup(func(q *model.Builder[models.Exam]) *model.Builder[models.Exam] {
		return q.WhereNull("track_id").OrWhereRelationEq("track", "slug", user.TrackSlug())
	})
}

func Eligible(user *models.User, exam *models.Exam) bool {
	if user.Role != models.StudentRole || exam.TrackID == nil {
		return true
	}

	return exam.Track != nil && exam.Track.Slug == user.TrackSlug()
}

// State names where an exam stands for students: upcoming, live, ended, or open for a mock exam.
func State(e *models.Exam, now time.Time) string {
	switch {
	case e.Kind == models.MockExam:
		return "open"
	case e.StartsAt != nil && now.Before(*e.StartsAt):
		return "upcoming"
	case e.EndsAt != nil && !now.Before(*e.EndsAt):
		return "ended"
	default:
		return "live"
	}
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	now := date.Now(r)

	list, err := Published(r).With("track.level").WithCount("questions").
		OrderByRaw("case when kind = 'live' then 0 else 1 end").
		OrderByDesc("starts_at").OrderByDesc("id").
		Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, len(list))
	for i, e := range list {
		ids[i] = e.ID
	}
	sittings := map[int64]*models.Attempt{}
	if len(ids) > 0 {
		mine, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereIn("exam_id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for i := range mine {
			sittings[*mine[i].ExamID] = &mine[i]
		}
	}

	exams := make([]listedExam, len(list))
	for i, e := range list {
		exams[i] = listedExam{Exam: e, State: State(&e, now), Sitting: sittings[e.ID], Eligible: Eligible(user, &e)}
	}

	return inertia.Render("Exams/Index", inertia.Props{"exams": exams, "now": now})
}

type Filters struct {
	District string `json:"district"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	exam, err := Published(r).With("track.level").WithCount("questions").FromRoute(r, "exam")
	if err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)

	sitting, err := model.Query[models.Attempt]().WhereEq("exam_id", exam.ID).WhereEq("user_id", user.ID).First(r)
	var mine *models.Attempt
	switch {
	case err == nil:
		mine = &sitting
	case !db.IsNotFound(err):
		return web.Fail(err)
	}

	props := inertia.Props{
		"exam":      exam,
		"state":     State(&exam, now),
		"eligible":  Eligible(user, &exam),
		"sitting":   mine,
		"now":       now,
		"filters":   filters,
		"districts": profile.Districts,
		"ranks":     nil,
		"mine":      nil,
		"sat":       0,
	}

	props["merit_open"] = exam.MeritOpen()
	props["other_device"] = mine != nil && actions.CheckDevice(mine, actions.DeviceID(r)) != nil
	if Eligible(user, &exam) && exam.ResultsOpen(now) && exam.MeritOpen() {
		ranks, me, err := actions.Ranks(r, &exam, filters.District, user.ID, 50)
		if err != nil {
			return web.Fail(err)
		}
		props["ranks"] = ranks
		props["mine"] = me
	}
	sat, err := model.Query[models.Attempt]().WhereEq("exam_id", exam.ID).WhereNotNull("submitted_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	props["sat"] = sat

	return inertia.Render("Exams/Show", props)
}
