package learn

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/seo"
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
		Slug    string
		Level   string
		LevelBn string
		Name    string
		NameBn  string
	}](r, `select t.slug, l.name_en as level, l.name_bn as level_bn, t.name_en as name, t.name_bn from tracks t join levels l on l.id = t.level_id order by l.sort, t.sort`)
	if err != nil {
		return web.Fail(err)
	}
	options := make([]trackOption, len(tracks))
	for i, t := range tracks {
		options[i] = trackOption{Slug: t.Slug, Name: nameOf(r, t.Level, t.LevelBn) + " · " + nameOf(r, t.Name, t.NameBn), Selected: t.Slug == track}
	}
	path := "/circulars"
	if at.Number > 1 {
		path += "?page=" + strconv.Itoa(at.Number)
	}
	words := seo.Describe(r, "circulars", seo.About{Path: path})

	return show(r, "learn.circulars", words, struct {
		page
		Intro     seo.Text
		Circulars *pagination.Paginator[circularRow]
		Upcoming  []circularRow
		Tracks    []trackOption
		Track     string
		Kind      string
	}{pageOf(r), words.Intro, rows, upcoming, options, track, kind})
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
		names, err = db.Table("tracks").WhereIn("slug", c.Tracks.V).OrderBy("level_id").OrderBy("sort").Pluck[string](r, nameOf(r, "name_en", "name_bn"))
		if err != nil {
			return web.Fail(err)
		}
	}
	row := circularRowOf(r, c)
	crumbs := []seo.Crumb{{Name: nameOf(r, "Circulars", "বিজ্ঞপ্তি"), Path: "/circulars"}}
	title := nameOf(r, c.TitleEn, c.TitleBn)
	words := seo.Describe(r, "circular", seo.About{
		Path: c.Path(), Crumbs: append(crumbs, seo.Crumb{Name: title, Path: c.Path()}),
		Values: seo.Blanks{"circular": title, "circular_en": c.TitleEn, "organisation": c.Organisation, "deadline": row.Deadline},
	})

	return show(r, "learn.circular", words, struct {
		page
		Circular circularRow
		Tracks   []string
		Learn    bool
	}{
		page:     pageOf(r, crumbs...),
		Circular: row, Tracks: names, Learn: cfg.Public.Learn.On,
	})
}
