// Package adminroutines lets exam managers keep each group's exam timetable, which students see as a countdown.
package adminroutines

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

// LocalTime is how the datetime-local field sends a time: Bangladesh time, without a zone.
const LocalTime = "2006-01-02T15:04"

func Index(r *web.Request) *web.Response {
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.ExamsManage)
	routines, err := actions.InTrackScope(model.Query[models.ExamRoutine](), "track_id", scopes, everywhere).With("track").
		WhereGt("starts_at", date.Now(r).AddDate(0, 0, -30)).OrderBy("starts_at").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := model.Query[models.Track]().OrderBy("level_id").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Routines", inertia.Props{"routines": routines, "tracks": tracks, "now": date.Now(r)})
}

type Form struct {
	TrackID     int64  `json:"track_id"`
	PaperNameEn string `json:"paper_name_en"`
	PaperNameBn string `json:"paper_name_bn"`
	StartsAt    string `json:"starts_at"`
	Link        string `json:"link"`
	SourceName  string `json:"source_name"`
	SourceLink  string `json:"source_link"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TrackID, rule.Required, model.Exists[models.Track]()),
		rule.Field(&f.PaperNameEn, rule.Required, rule.Max(150)),
		rule.Field(&f.PaperNameBn, rule.Required, rule.Max(150)),
		rule.Field(&f.StartsAt, rule.Required, rule.DateFormat(LocalTime)),
		rule.Field(&f.Link, rule.Max(500), rule.When(f.Link != "", rule.URLSchemes("https", "http"))),
		rule.Field(&f.SourceName, rule.Max(150), rule.When(f.SourceLink != "", rule.Required)),
		rule.Field(&f.SourceLink, rule.Max(500), rule.When(f.SourceLink != "", rule.URLSchemes("https", "http"))),
	)
}

func (f *Form) values() db.Values {
	starts, _ := time.ParseInLocation(LocalTime, f.StartsAt, actions.Dhaka)

	return db.Values{
		"track_id": f.TrackID, "paper_name_en": f.PaperNameEn, "paper_name_bn": f.PaperNameBn, "starts_at": starts,
		"link": filled(f.Link), "source_name": filled(f.SourceName), "source_link": filled(f.SourceLink),
	}
}

func filled(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	v := form.values()
	paper := models.ExamRoutine{
		TrackID: form.TrackID, PaperNameEn: form.PaperNameEn, PaperNameBn: form.PaperNameBn,
		StartsAt: v["starts_at"].(time.Time), Link: filled(form.Link), SourceName: filled(form.SourceName), SourceLink: filled(form.SourceLink),
	}
	if err := model.Create(r, &paper); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "routine.added", "exam_routine", paper.ID, map[string]any{"paper": paper.PaperNameEn, "track_id": paper.TrackID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Paper added to the routine.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.ExamRoutine](r, "routine")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	before := paper
	if err := model.Update(r, &paper, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "routine.updated", "exam_routine", paper.ID, map[string]any{
		"from": map[string]any{"paper": before.PaperNameEn, "starts_at": before.StartsAt},
		"to":   map[string]any{"paper": paper.PaperNameEn, "starts_at": paper.StartsAt},
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Paper saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.ExamRoutine](r, "routine")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &paper); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "routine.removed", "exam_routine", paper.ID, map[string]any{"paper": paper.PaperNameEn, "track_id": paper.TrackID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Paper removed.")

	return web.Back()
}
