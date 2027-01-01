// Package admincirculars lets staff post admission and job circulars, which students of the named groups see and are
// reminded about before the deadline.
package admincirculars

import (
	"cmp"
	"strings"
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

	categories, err := model.Query[models.JobCategory]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Circulars", inertia.Props{"units": units, "circulars": circulars, "levels": levels, "categories": categories, "now": date.Now(r), "followers": followers})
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
	// The rest is for job circulars. JobCategoryID is 0 for none, and Vacancies 0 when the notice does not say.
	JobCategoryID int64  `json:"job_category_id"`
	Vacancies     int    `json:"vacancies"`
	Pay           string `json:"pay"`
	AgeLimit      string `json:"age_limit"`
	Qualification string `json:"qualification"`
	Fee           string `json:"fee"`
	Posts         []Post `json:"posts"`
	HowToApply    string `json:"how_to_apply"`
	ApplyLink     string `json:"apply_link"`
	NoticeNo      string `json:"notice_no"`
	NoticedOn     string `json:"noticed_on"`
	CheckedOn     string `json:"checked_on"`
}

// Post is one job in a circular.
type Post struct {
	Name   string `json:"name"`
	Places int    `json:"places"`
	Pay    string `json:"pay"`
	Needs  string `json:"needs"`
}

func (p *Post) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Name, rule.Required, rule.Max(200)),
		rule.Field(&p.Places, rule.Between(0, 100000)),
		rule.Field(&p.Pay, rule.Max(200)),
		rule.Field(&p.Needs, rule.Max(1000)),
	)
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
		rule.Field(&f.JobCategoryID, rule.When(f.JobCategoryID != 0, model.Exists[models.JobCategory]())),
		rule.Field(&f.Vacancies, rule.Between(0, 1000000)),
		rule.Field(&f.Pay, rule.Max(200)),
		rule.Field(&f.AgeLimit, rule.Max(300)),
		rule.Field(&f.Qualification, rule.Max(2000)),
		rule.Field(&f.Fee, rule.Max(300)),
		rule.Field(&f.Posts, rule.Max(100)),
		rule.Field(&f.HowToApply, rule.Max(3000)),
		rule.Field(&f.ApplyLink, rule.When(f.ApplyLink != "", rule.Max(500), rule.URLSchemes("https", "http"))),
		rule.Field(&f.NoticeNo, rule.Max(150)),
		rule.Field(&f.NoticedOn, rule.When(f.NoticedOn != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.CheckedOn, rule.When(f.CheckedOn != "", rule.DateFormat(time.DateOnly))),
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

// text is an optional text, nil when it is empty.
func text(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}

	return &s
}

// fill puts the form's answers into c. What is only for the other kind of circular is emptied.
func (f *Form) fill(c *models.Circular) {
	c.Kind, c.TitleEn, c.TitleBn, c.Organisation = f.Kind, f.TitleEn, f.TitleBn, f.Organisation
	c.Slug, c.Details = actions.Slugify(f.TitleEn, 80), text(f.Details)
	c.Deadline, _ = time.ParseInLocation(adminroutines.LocalTime, f.Deadline, actions.Dhaka)
	c.ApplyFrom, c.AdmitCardOn, c.ExamOn, c.ResultOn = day(f.ApplyFrom), day(f.AdmitCardOn), day(f.ExamOn), day(f.ResultOn)
	c.ExamTime, c.DatesTentative = text(f.ExamTime), f.DatesTentative
	c.Link, c.Published = f.Link, f.Published
	c.Tracks.V = append([]string{}, f.Tracks...)

	c.AdmissionUnitID = nil
	if f.AdmissionUnitID != 0 && f.Kind == models.CircularAdmission {
		c.AdmissionUnitID = &f.AdmissionUnitID
	}

	c.JobCategoryID, c.Vacancies, c.Pay, c.AgeLimit, c.Qualification, c.Fee = nil, nil, nil, nil, nil, nil
	c.Posts.V, c.HowToApply, c.ApplyLink, c.NoticeNo, c.NoticedOn, c.CheckedOn = []models.JobPost{}, nil, nil, nil, nil, nil
	if f.Kind != models.CircularJob {
		return
	}
	if f.JobCategoryID != 0 {
		c.JobCategoryID = &f.JobCategoryID
	}
	places := 0
	for _, p := range f.Posts {
		c.Posts.V = append(c.Posts.V, models.JobPost(p))
		places += p.Places
	}
	// The posts add up to the total unless staff typed another one.
	if total := cmp.Or(f.Vacancies, places); total > 0 {
		c.Vacancies = &total
	}
	c.Pay, c.AgeLimit, c.Qualification, c.Fee = text(f.Pay), text(f.AgeLimit), text(f.Qualification), text(f.Fee)
	c.HowToApply, c.ApplyLink, c.NoticeNo = text(f.HowToApply), text(f.ApplyLink), text(f.NoticeNo)
	c.NoticedOn, c.CheckedOn = day(f.NoticedOn), day(f.CheckedOn)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.order(); field != "" {
		return web.Invalid(field, message)
	}
	c := models.Circular{CreatedBy: &models.CurrentUser(r).ID}
	form.fill(&c)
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
	form.fill(&c)
	if err := model.Save(r, &c); err != nil {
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
