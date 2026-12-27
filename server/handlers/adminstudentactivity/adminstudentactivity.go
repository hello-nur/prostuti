// Package adminstudentactivity shows staff what each student did day by day, with graphs and a log, so they can see what
// helps students study. It also sets what is kept about the pages students open.
package adminstudentactivity

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profile"
	"app/models"
	"app/permissions"
	"app/settings"
)

const (
	// MostDays is the longest time one page shows, a little over a quarter of a year.
	MostDays = 92
	// listDays and studentDays are what the list and one student's page show until staff pick dates.
	listDays    = 7
	studentDays = 30
)

// Dates are the first and last Bangladesh day asked for, such as 2026-12-01.
type Dates struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Span reads the dates, or the last few days when there are none. Dates in the wrong order or too far apart are brought
// back in.
func (d Dates) Span(r *web.Request, days int) (from, to time.Time) {
	today := actions.Today(r)
	to, err := actions.ParseDay(d.To)
	if err != nil || to.After(today) {
		to = today
	}
	from, err = actions.ParseDay(d.From)
	if err != nil || from.After(to) {
		from = to.AddDate(0, 0, 1-days)
	}
	if first := to.AddDate(0, 0, 1-MostDays); from.Before(first) {
		from = first
	}

	return from, to
}

type Filters struct {
	Dates    `json:",inline"`
	Search   string `json:"search"`
	Track    string `json:"track"`
	District string `json:"district"`
}

type row struct {
	ID         int64                 `json:"id"`
	Name       string                `json:"name"`
	Track      *string               `json:"track"`
	District   *string               `json:"district"`
	LastSeenAt *time.Time            `json:"last_seen_at"`
	Totals     actions.StudentTotals `json:"totals"`
}

// Index lists the students who were active in the dates, or everyone who matches a search.
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	from, to := filters.Span(r, listDays)
	start, end := actions.Span(from, to)
	me := models.CurrentUser(r)
	access, err := me.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.StudentsActivity)

	q := actions.InStudentScope(model.Query[models.User]().With("student").WhereEq("role", models.StudentRole), "id", scopes, everywhere)
	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", like, false).OrWhereLike("email", like, false).OrWhereLike("phone", like, false)
		})
	} else {
		q = q.WhereRaw(actions.ActiveSQL("users.id"), start, end, start, end)
	}
	if filters.Track != "" || filters.District != "" {
		q = q.WhereHas("student", func(q *model.Builder[models.Student]) *model.Builder[models.Student] {
			if filters.Track != "" {
				q = q.WhereEq("track", filters.Track)
			}
			if filters.District != "" {
				q = q.WhereEq("district", filters.District)
			}
			return q
		})
	}
	page, err := q.OrderByRaw("(select s.last_seen_at from students s where s.user_id = users.id) desc nulls last").OrderByDesc("id").
		Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	ids := []int64{}
	for _, u := range page.Items() {
		ids = append(ids, u.ID)
	}
	totals, err := actions.TotalsOf(r, ids, from, to)
	if err != nil {
		return web.Fail(err)
	}
	rows := page.WithQueryString().Map(func(u models.User) row {
		one := row{ID: u.ID, Name: u.Name, Totals: totals[u.ID]}
		if s := u.Student; s != nil {
			one.Track, one.District, one.LastSeenAt = s.Track, s.District, s.LastSeenAt
		}
		return one
	})

	tracks, err := trackNames(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/StudentActivity/Index", inertia.Props{
		"students":  rows,
		"filters":   Filters{Dates: shown(from, to), Search: filters.Search, Track: filters.Track, District: filters.District},
		"today":     actions.Today(r).Format(time.DateOnly),
		"tracks":    tracks,
		"districts": profile.Districts,
		"kept":      cfg.Activity,
		"mostKept":  settings.MostActivityDays,
		"canKeep":   me.Can(r, permissions.SettingsEdit, models.Anywhere),
	})
}

type track struct {
	Slug   string `json:"slug" db:"slug"`
	NameEn string `json:"name_en" db:"name_en"`
	NameBn string `json:"name_bn" db:"name_bn"`
}

func trackNames(r *web.Request) ([]track, error) {
	return db.Select[track](r, `select t.slug, l.name_en || ' · ' || t.name_en as name_en, l.name_bn || ' · ' || t.name_bn as name_bn
		from tracks t join levels l on l.id = t.level_id order by l.sort, t.sort, t.id`)
}

func shown(from, to time.Time) Dates {
	return Dates{From: from.Format(time.DateOnly), To: to.Format(time.DateOnly)}
}

// Student is the student in the address, when the signed-in staff member may see their activity.
func Student(r *web.Request) (*models.User, error) {
	user, err := model.Query[models.User]().With("student").WhereEq("role", models.StudentRole).FromRoute(r, "user")
	if err != nil {
		return nil, err
	}
	target, err := models.StudentTarget(r, user.ID)
	if err != nil {
		return nil, err
	}
	if !models.CurrentUser(r).Can(r, permissions.StudentsActivity, target) {
		return nil, auth.DenyAsNotFound()
	}

	return &user, nil
}

type showQuery struct {
	Dates `json:",inline"`
	// Day is the day whose log is shown.
	Day string `json:"day"`
}

// Show draws one student's days as graphs and lists everything they did on one of them.
func Show(r *web.Request) *web.Response {
	user, err := Student(r)
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[showQuery]()
	if err != nil {
		return web.Fail(err)
	}
	from, to := query.Span(r, studentDays)
	activity, err := actions.ActivityOf(r, user.ID, from, to)
	if err != nil {
		return web.Fail(err)
	}
	day, err := actions.ParseDay(query.Day)
	if err != nil || day.Before(from) || day.After(to) {
		day = latest(activity.Days, to)
	}
	log, err := actions.ActivityLog(r, user.ID, day, day)
	if err != nil {
		return web.Fail(err)
	}
	streak, err := actions.StreakOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := trackNames(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := noteView(r, user.ID); err != nil {
		return web.Fail(err)
	}

	student := map[string]any{"id": user.ID, "name": user.Name, "joined_at": user.CreatedAt, "last_login_at": user.LastLoginAt,
		"streak": streak.Current, "best_streak": streak.Best}
	if s := user.Student; s != nil {
		student["track"], student["district"], student["institution"] = "", s.District, s.Institution
		student["last_seen_at"] = s.LastSeenAt
		for _, t := range tracks {
			if s.Track != nil && t.Slug == *s.Track {
				student["track"] = t.NameEn
			}
		}
	}

	return inertia.Render("Admin/StudentActivity/Show", inertia.Props{
		"student":  student,
		"dates":    shown(from, to),
		"today":    actions.Today(r).Format(time.DateOnly),
		"activity": activity,
		"day":      day.Format(time.DateOnly),
		"log":      log,
		"kept":     cfg.Activity,
	})
}

// latest is the last day on which the student did something, or fallback when there is none.
func latest(days []actions.ActivityDay, fallback time.Time) time.Time {
	for i := len(days) - 1; i >= 0; i-- {
		if d := days[i]; d.Answers > 0 || d.Minutes > 0 || d.XP > 0 {
			return d.Day
		}
	}

	return fallback
}

// noteView writes in the audit log that a staff member looked at a student's activity, once a day for each student.
func noteView(r *web.Request, studentID int64) error {
	const action = "student.activity_viewed"
	since, _ := actions.Span(actions.Today(r), actions.Today(r))
	noted, err := db.Table("audit_logs").WhereEq("action", action).WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("subject_id", studentID).WhereGe("created_at", since).Exists(r)
	if err != nil || noted {
		return err
	}

	return actions.Audit(r, action, "user", studentID, nil)
}

type Form struct {
	settings.Activity `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.KeepDays, rule.Required, rule.Between(7, settings.MostActivityDays)))
}

// Update sets what is kept about the pages students open. Fewer days take effect with the next hourly sweep.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Activity
	cfg.Activity = form.Activity
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.activity_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Activity}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Activity settings saved.")

	return web.Back()
}
