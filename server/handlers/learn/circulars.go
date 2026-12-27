package learn

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/look"
	"app/models"
	"app/settings"
)

type circularRow struct {
	models.Circular
	Deadline  string
	ApplyFrom string
	DaysLeft  int
	Closed    bool
	NotYet    bool
	KindEn    string
	KindBn    string
	AdmitCard string
	Exam      string
	Result    string
}

func circularRowOf(r *web.Request, c models.Circular) circularRow {
	now := date.Now(r)
	row := circularRow{
		Circular: c, Deadline: c.Deadline.In(actions.Dhaka).Format("Mon 2 Jan 2006, 3:04 PM"),
		DaysLeft: int(c.Deadline.Sub(now).Hours() / 24), Closed: !c.Deadline.After(now),
		KindEn: "Job", KindBn: "চাকরি",
	}
	if c.Kind == models.CircularAdmission {
		row.KindEn, row.KindBn = "Admission", "ভর্তি"
	}
	if c.ApplyFrom != nil {
		row.ApplyFrom = c.ApplyFrom.Format("2 Jan 2006")
		row.NotYet = actions.Today(r).Before(*c.ApplyFrom)
	}
	if c.AdmitCardOn != nil {
		row.AdmitCard = c.AdmitCardOn.Format("Mon 2 Jan 2006")
	}
	if c.ExamOn != nil {
		row.Exam = c.ExamOn.Format("Mon 2 Jan 2006")
		if c.ExamTime != nil {
			if at, err := time.Parse("15:04", *c.ExamTime); err == nil {
				row.Exam += at.Format(", 3:04 PM")
			}
		}
	}
	if c.ResultOn != nil {
		row.Result = c.ResultOn.Format("Mon 2 Jan 2006")
	}

	return row
}

type trackOption struct {
	Slug     string
	Name     string
	Selected bool
}

// Circulars lists the open admission and job circulars, for one group when asked or, for a signed-in student, their own.
func Circulars(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Public.Circulars.On {
		return web.Abort(404)
	}
	track := r.URL.Query().Get("track")
	if track == "" {
		if u := models.CurrentUser(r); u != nil {
			if s, err := model.Query[models.Student]().WhereEq("user_id", u.ID).First(r); err == nil && s.Track != nil {
				track = *s.Track
			}
		}
	}
	if track == "all" {
		track = ""
	}
	kind := r.URL.Query().Get("kind")
	if kind != models.CircularAdmission && kind != models.CircularJob {
		kind = ""
	}
	list, err := actions.OpenCirculars(r, track, kind)
	if err != nil {
		return web.Fail(err)
	}
	at := r.Page(20)
	from := min(at.Offset(), len(list))
	rows := pagination.New(list[from:min(from+at.Size, len(list))], len(list), at).WithQueryString().
		Map(func(c models.Circular) circularRow { return circularRowOf(r, c) })
	calendar, err := actions.ExamCalendar(r, 0, track)
	if err != nil {
		return web.Fail(err)
	}
	upcoming := []circularRow{}
	for _, e := range calendar {
		if e.ExamOn != nil && !e.ExamOn.Before(actions.Today(r)) && (kind == "" || e.Kind == kind) {
			upcoming = append(upcoming, circularRowOf(r, e.Circular))
		}
	}
	tracks, err := db.Select[struct {
		Slug  string
		Level string
		Name  string
	}](r, `select t.slug, l.name_en as level, t.name_en as name from tracks t join levels l on l.id = t.level_id order by l.sort, t.sort`)
	if err != nil {
		return web.Fail(err)
	}
	options := make([]trackOption, len(tracks))
	for i, t := range tracks {
		options[i] = trackOption{Slug: t.Slug, Name: t.Level + " · " + t.Name, Selected: t.Slug == track}
	}
	head.Merge(r, head.Head{Title: cfg.Public.Circulars.Title, TitleTemplate: titles, Description: cfg.Public.Circulars.Description})

	return web.View("learn.circulars", struct {
		page
		Circulars *pagination.Paginator[circularRow]
		Upcoming  []circularRow
		Tracks    []trackOption
		Track     string
		Kind      string
	}{page{SignedIn: signedIn(r), Look: look.Of(r), Bangla: lang.Of(r) == lang.Bangla, Place: "exams"}, rows, upcoming, options, track, kind})
}

// Circular is one circular's public page: dates, who it is for, and the official link.
func Circular(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Public.Circulars.On {
		return web.Abort(404)
	}
	param := r.PathValue("circular")
	idPart, _, _ := strings.Cut(param, "-")
	id, err := strconv.ParseInt(idPart, 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	c, err := model.Query[models.Circular]().WhereEq("id", id).WhereEq("published", true).First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	if param != strings.TrimPrefix(c.Path(), "/circulars/") {
		return web.Redirect(c.Path()).WithStatus(301)
	}
	names := []string{}
	if len(c.Tracks.V) > 0 {
		names, err = db.Table("tracks").WhereIn("slug", c.Tracks.V).OrderBy("level_id").OrderBy("sort").Pluck[string](r, "name_en")
		if err != nil {
			return web.Fail(err)
		}
	}
	row := circularRowOf(r, c)
	head.Merge(r, head.Head{
		Title: fmt.Sprintf("%s · %s", c.TitleEn, c.Organisation), TitleTemplate: titles,
		Description: fmt.Sprintf("%s circular: %s. Apply by %s. Official link, dates and free practice on Prostuti.", row.KindEn, c.TitleEn, row.Deadline),
	})

	return web.View("learn.circular", struct {
		page
		Circular circularRow
		Tracks   []string
		Learn    bool
	}{
		page:     page{SignedIn: signedIn(r), Look: look.Of(r), Bangla: lang.Of(r) == lang.Bangla, Place: "exams", Crumbs: []crumb{{"Circulars", "/circulars"}}},
		Circular: row, Tracks: names, Learn: cfg.Public.Learn.On,
	})
}
