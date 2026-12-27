// Package exams shows students the exams built for their group: live exams at a fixed time and ready-made mock exams.
package exams

import (
	"slices"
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
	now := date.Now(r)
	list := func() *model.Builder[models.Exam] { return Published(r).With("track.level").WithCount("questions") }

	live, err := list().WhereEq("kind", models.LiveExam).WhereRaw("(ends_at is null or ends_at > ?)", now).
		OrderBy("starts_at").OrderBy("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	mocks, err := list().WhereEq("kind", models.MockExam).OrderByDesc("id").Paginate(r, r.PageNamed("tests", 10))
	if err != nil {
		return web.Fail(err)
	}
	past, err := list().WhereEq("kind", models.LiveExam).WhereRaw("ends_at <= ?", now).
		OrderByDesc("starts_at").OrderByDesc("id").Paginate(r, r.PageNamed("past", 10))
	if err != nil {
		return web.Fail(err)
	}
	listed, err := lister(r, now, slices.Concat(live, mocks.Items(), past.Items()))
	if err != nil {
		return web.Fail(err)
	}
	running := make([]listedExam, len(live))
	for i, e := range live {
		running[i] = listed(e)
	}

	return inertia.Render("Exams/Index", inertia.Props{
		"live": running, "mocks": mocks.WithQueryString().Map(listed), "past": past.WithQueryString().Map(listed), "now": now,
	})
}

// lister returns how the signed-in student sees each of exams in a list.
func lister(r *web.Request, now time.Time, exams []models.Exam) (func(models.Exam) listedExam, error) {
	user := models.CurrentUser(r)
	ids := make([]int64, len(exams))
	for i, e := range exams {
		ids[i] = e.ID
	}
	mine, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereIn("exam_id", ids).Get(r)
	if err != nil {
		return nil, err
	}
	sittings := map[int64]*models.Attempt{}
	for i := range mine {
		sittings[*mine[i].ExamID] = &mine[i]
	}

	return func(e models.Exam) listedExam {
		return listedExam{Exam: e, State: State(&e, now), Sitting: sittings[e.ID], Eligible: Eligible(user, &e)}
	}, nil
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
