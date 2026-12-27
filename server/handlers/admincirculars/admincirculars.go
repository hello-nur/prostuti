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
	since := date.Now(r).AddDate(0, -3, 0)
	circulars, err := model.Query[models.Circular]().WhereRaw("(deadline > ? or exam_on > ? or result_on > ?)", since, since, since).
		OrderByDesc("deadline").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, len(circulars.Items()))
	for i, c := range circulars.Items() {
		ids[i] = c.ID
	}
	counts, err := db.Select[struct {
		CircularID int64
		Students   int
	}](r, `select circular_id, cast(count(*) as integer) as students from circular_follows
		where circular_id = any(?) group by circular_id`, ids)
	if err != nil {
		return web.Fail(err)
	}
	followers := map[int64]int{}
	for _, c := range counts {
		followers[c.CircularID] = c.Students
	}
	levels, err := model.Query[models.Level]().OrderBy("sort").
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] { return q.OrderBy("sort") }).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	units, err := model.Query[models.AdmissionUnit]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Circulars", inertia.Props{"units": units, "circulars": circulars, "levels": levels, "now": date.Now(r), "followers": followers})
}

type Form struct {
	Kind           string   `json:"kind"`
	TitleEn        string   `json:"title_en"`
	TitleBn        string   `json:"title_bn"`
	Organisation   string   `json:"organisation"`
	Details        string   `json:"details"`
	ApplyFrom      string   `json:"apply_from"`
	Deadline       string   `json:"deadline"`
	AdmitCardOn    string   `json:"admit_card_on"`
	ExamOn         string   `json:"exam_on"`
	ExamTime       string   `json:"exam_time"`
	ResultOn       string   `json:"result_on"`
	DatesTentative bool     `json:"dates_tentative"`
	Link           string   `json:"link"`
	Tracks         []string `json:"tracks"`
	Published      bool     `json:"published"`
	// AdmissionUnitID is the university unit the dates are for, 0 for none.
	AdmissionUnitID int64 `json:"admission_unit_id"`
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
		rule.Field(&f.AdmitCardOn, rule.When(f.AdmitCardOn != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.ExamOn, rule.When(f.ExamOn != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.ExamTime, rule.When(f.ExamTime != "", rule.DateFormat("15:04"))),
		rule.Field(&f.ResultOn, rule.When(f.ResultOn != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.DatesTentative),
		rule.Field(&f.Link, rule.Required, rule.Max(500), rule.URLSchemes("https", "http")),
		rule.Field(&f.Tracks, rule.Max(50), rule.Each(model.Exists[models.Track]("slug"))),
		rule.Field(&f.Published),
		rule.Field(&f.AdmissionUnitID, rule.When(f.AdmissionUnitID != 0, model.Exists[models.AdmissionUnit]())),
	)
}

// order finds a date that comes before the step it follows; ISO dates sort as text.
func (f *Form) order() (field, message string) {
	switch {
	case f.ExamOn != "" && f.ExamOn < f.Deadline[:len(time.DateOnly)]:
		return "exam_on", "The exam must be on or after the application deadline."
	case f.ExamTime != "" && f.ExamOn == "":
		return "exam_time", "Set the exam date first."
	case f.AdmitCardOn != "" && f.ExamOn != "" && f.AdmitCardOn > f.ExamOn:
		return "admit_card_on", "The admit card must come out on or before the exam day."
	case f.ResultOn != "" && f.ExamOn != "" && f.ResultOn < f.ExamOn:
		return "result_on", "The result must be on or after the exam day."
	}

	return "", ""
}

// day reads an optional date.
func day(s string) *time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return nil
	}

	return &t
}

func (f *Form) values() db.Values {
	deadline, _ := time.ParseInLocation(adminroutines.LocalTime, f.Deadline, actions.Dhaka)
	var examTime *string
	if f.ExamTime != "" {
		examTime = &f.ExamTime
	}
	var details *string
	if f.Details != "" {
		details = &f.Details
	}
	tracks := f.Tracks
	if tracks == nil {
		tracks = []string{}
	}

	var unit *int64
	if f.AdmissionUnitID != 0 && f.Kind == models.CircularAdmission {
		unit = &f.AdmissionUnitID
	}

	return db.Values{
		"admission_unit_id": unit,
		"kind":              f.Kind, "title_en": f.TitleEn, "title_bn": f.TitleBn, "organisation": f.Organisation,
		"slug": actions.Slugify(f.TitleEn, 80), "details": details, "apply_from": day(f.ApplyFrom), "deadline": deadline,
		"admit_card_on": day(f.AdmitCardOn), "exam_on": day(f.ExamOn), "exam_time": examTime, "result_on": day(f.ResultOn),
		"dates_tentative": f.DatesTentative,
		"link":            f.Link, "tracks": db.JSON[[]string]{V: tracks}, "published": f.Published,
	}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.order(); field != "" {
		return web.Invalid(field, message)
	}
	v := form.values()
	user := models.CurrentUser(r)
	c := models.Circular{
		Kind: form.Kind, TitleEn: form.TitleEn, TitleBn: form.TitleBn, Organisation: form.Organisation,
		Slug: v["slug"].(string), Details: v["details"].(*string), ApplyFrom: v["apply_from"].(*time.Time),
		Deadline: v["deadline"].(time.Time), Link: form.Link, Tracks: v["tracks"].(db.JSON[[]string]),
		AdmitCardOn: day(form.AdmitCardOn), ExamOn: day(form.ExamOn), ExamTime: v["exam_time"].(*string), ResultOn: day(form.ResultOn),
		DatesTentative: form.DatesTentative, Published: form.Published, AdmissionUnitID: v["admission_unit_id"].(*int64), CreatedBy: &user.ID,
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
	if field, message := form.order(); field != "" {
		return web.Invalid(field, message)
	}
	before := c
	if err := model.Update(r, &c, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "circular.updated", "circular", c.ID, map[string]any{
		"from": map[string]any{"title": before.TitleEn, "deadline": before.Deadline, "exam_on": before.ExamOn, "result_on": before.ResultOn, "tracks": before.Tracks.V, "published": before.Published},
		"to":   map[string]any{"title": c.TitleEn, "deadline": c.Deadline, "exam_on": c.ExamOn, "result_on": c.ResultOn, "tracks": c.Tracks.V, "published": c.Published},
	}); err != nil {
		return web.Fail(err)
	}
	if err := actions.ExamDateChanged(r, before, c); err != nil {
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
