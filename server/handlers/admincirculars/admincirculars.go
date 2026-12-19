// Package admincirculars lets staff post admission and job circulars, which students of the named groups see and are
// reminded about before the deadline.
package admincirculars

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
	"app/handlers/adminroutines"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	circulars, err := model.Query[models.Circular]().WhereGt("deadline", date.Now(r).AddDate(0, -3, 0)).
		OrderByDesc("deadline").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	levels, err := model.Query[models.Level]().OrderBy("sort").
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] { return q.OrderBy("sort") }).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Circulars", inertia.Props{"circulars": circulars, "levels": levels, "now": date.Now(r)})
}

type Form struct {
	Kind         string   `json:"kind"`
	TitleEn      string   `json:"title_en"`
	TitleBn      string   `json:"title_bn"`
	Organisation string   `json:"organisation"`
	Details      string   `json:"details"`
	ApplyFrom    string   `json:"apply_from"`
	Deadline     string   `json:"deadline"`
	Link         string   `json:"link"`
	Tracks       []string `json:"tracks"`
	Published    bool     `json:"published"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.CircularAdmission, models.CircularJob)),
		rule.Field(&f.TitleEn, rule.Required, rule.Max(200)),
		rule.Field(&f.TitleBn, rule.Required, rule.Max(300)),
		rule.Field(&f.Organisation, rule.Required, rule.Max(200)),
		rule.Field(&f.Details, rule.Max(5000)),
		rule.Field(&f.ApplyFrom, rule.When(f.ApplyFrom != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.Deadline, rule.Required, rule.DateFormat(adminroutines.LocalTime)),
		rule.Field(&f.Link, rule.Required, rule.Max(500), rule.URLSchemes("https", "http")),
		rule.Field(&f.Tracks, rule.Max(50), rule.Each(model.Exists[models.Track]("slug"))),
		rule.Field(&f.Published),
	)
}

func (f *Form) values() db.Values {
	deadline, _ := time.ParseInLocation(adminroutines.LocalTime, f.Deadline, actions.Dhaka)
	var from *time.Time
	if t, err := time.Parse(time.DateOnly, f.ApplyFrom); err == nil {
		from = &t
	}
	var details *string
	if f.Details != "" {
		details = &f.Details
	}
	tracks := f.Tracks
	if tracks == nil {
		tracks = []string{}
	}

	return db.Values{
		"kind": f.Kind, "title_en": f.TitleEn, "title_bn": f.TitleBn, "organisation": f.Organisation,
		"slug": actions.Slugify(f.TitleEn, 80), "details": details, "apply_from": from, "deadline": deadline,
		"link": f.Link, "tracks": db.JSON[[]string]{V: tracks}, "published": f.Published,
	}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	v := form.values()
	user := models.CurrentUser(r)
	c := models.Circular{
		Kind: form.Kind, TitleEn: form.TitleEn, TitleBn: form.TitleBn, Organisation: form.Organisation,
		Slug: v["slug"].(string), Details: v["details"].(*string), ApplyFrom: v["apply_from"].(*time.Time),
		Deadline: v["deadline"].(time.Time), Link: form.Link, Tracks: v["tracks"].(db.JSON[[]string]),
		Published: form.Published, CreatedBy: &user.ID,
	}
	if err := model.Create(r, &c); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "circular.created", "circular", c.ID, map[string]any{"title": c.TitleEn, "deadline": c.Deadline, "tracks": c.Tracks.V}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Circular posted.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Circular](r, "circular")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	before := c
	if err := model.Update(r, &c, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "circular.updated", "circular", c.ID, map[string]any{
		"from": map[string]any{"title": before.TitleEn, "deadline": before.Deadline, "tracks": before.Tracks.V, "published": before.Published},
		"to":   map[string]any{"title": c.TitleEn, "deadline": c.Deadline, "tracks": c.Tracks.V, "published": c.Published},
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Circular saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Circular](r, "circular")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &c); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "circular.deleted", "circular", c.ID, map[string]any{"title": c.TitleEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Circular removed.")

	return web.Back()
}
