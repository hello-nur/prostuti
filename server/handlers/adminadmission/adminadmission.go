// Package adminadmission lets staff keep the university units of the admission section and the links to their past
// papers. Exam dates are circulars, which name the unit they are for.
package adminadmission

import (
	"fmt"
	"maps"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	units, err := model.Query[models.AdmissionUnit]().
		WithQuery("papers", func(q *model.Builder[models.AdmissionPaper]) *model.Builder[models.AdmissionPaper] {
			return q.OrderByRaw("session desc nulls last, id")
		}).OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range units {
		for j := range units[i].Papers {
			for _, part := range units[i].Papers[j].Pattern.V {
				units[i].Papers[j].Counted += part.Count
			}
		}
	}
	subjects, err := db.Select[struct {
		Slug   string `json:"slug"`
		NameEn string `json:"name_en"`
		NameBn string `json:"name_bn"`
	}](r, `select slug, name_en, name_bn from subjects s where exists (select 1 from subject_track st join tracks t on t.id = st.track_id
		join levels l on l.id = t.level_id where st.subject_id = s.id and l.slug in ('hsc', 'admission'))
		or exists (select 1 from admission_units u where jsonb_exists(u.subjects, s.slug)) order by sort, id`)
	if err != nil {
		return web.Fail(err)
	}
	all, err := catalog.AllTracks(r)
	if err != nil {
		return web.Fail(err)
	}
	tracks := []models.Track{}
	for _, t := range all {
		if t.Level.Slug == "hsc" || t.Level.Slug == "admission" {
			tracks = append(tracks, t)
		}
	}
	dates, err := db.Select[struct {
		AdmissionUnitID int64 `json:"admission_unit_id"`
		N               int   `json:"n"`
	}](r, `select admission_unit_id, cast(count(*) as integer) as n from circulars
		where admission_unit_id is not null and exam_on >= ? group by 1`, actions.Today(r))
	if err != nil {
		return web.Fail(err)
	}
	ahead := map[int64]int{}
	for _, d := range dates {
		ahead[d.AdmissionUnitID] = d.N
	}

	return inertia.Render("Admin/Admission", inertia.Props{"units": units, "subjects": subjects, "tracks": tracks, "ahead": ahead})
}

type Form struct {
	University   string   `json:"university"`
	Short        string   `json:"short"`
	Name         string   `json:"name"`
	Institution  string   `json:"institution"`
	Unit         string   `json:"unit"`
	Subjects     []string `json:"subjects"`
	Tracks       []string `json:"tracks"`
	Questions    int      `json:"questions"`
	Minutes      int      `json:"minutes"`
	NegativeMark float64  `json:"negative_mark"`
	// Split is how many questions the circular gives each subject, empty when it does not say.
	Split  map[string]int `json:"split"`
	Link   string         `json:"link"`
	Sort   int            `json:"sort"`
	Active bool           `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.University, rule.Required, rule.Max(200)),
		rule.Field(&f.Short, rule.Required, rule.Max(40)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Institution, rule.Required, rule.Max(100)),
		rule.Field(&f.Unit, rule.Max(40)),
		rule.Field(&f.Subjects, rule.Required, rule.Max(12), rule.Each(model.Exists[models.Subject]("slug"))),
		rule.Field(&f.Tracks, rule.Max(50), rule.Each(model.Exists[models.Track]("slug"))),
		rule.Field(&f.Questions, rule.Required, rule.Between(5, 100)),
		rule.Field(&f.Minutes, rule.Required, rule.Between(5, 180)),
		rule.Field(&f.NegativeMark, rule.Between(0.0, 1.0)),
		rule.Field(&f.Link, rule.Required, rule.Max(500), rule.URLSchemes("https", "http")),
		rule.Field(&f.Sort, rule.Between(0, 999)),
		rule.Field(&f.Active),
	)
}

// checkSplit says what is wrong with the questions of each subject, or "".
func (f *Form) checkSplit() string {
	total := 0
	for slug, n := range f.Split {
		if !slices.Contains(f.Subjects, slug) || n < 1 {
			return "Give questions only to subjects that are ticked, at least 1 each."
		}
		total += n
	}
	if total != 0 && total != f.Questions {
		return fmt.Sprintf("The subjects have %d questions together, and the test has %d.", total, f.Questions)
	}

	return ""
}

func text(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func (f *Form) values() db.Values {
	split := map[string]int{}
	maps.Copy(split, f.Split)

	return db.Values{
		"university": f.University, "short": f.Short, "name": f.Name, "institution": f.Institution, "unit": text(f.Unit),
		"subjects": db.JSON[[]string]{V: append([]string{}, f.Subjects...)}, "tracks": db.JSON[[]string]{V: append([]string{}, f.Tracks...)},
		"questions": f.Questions, "minutes": f.Minutes, "negative_mark": f.NegativeMark, "split": db.JSON[map[string]int]{V: split}, "link": f.Link, "sort": f.Sort, "active": f.Active,
	}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if message := form.checkSplit(); message != "" {
		return web.Invalid("split", message)
	}
	// The address is made once and kept, so a renamed unit keeps its links.
	base := actions.Slugify(form.Institution+" "+form.Unit, 50)
	slug := base
	for n := 2; ; n++ {
		taken, err := model.Query[models.AdmissionUnit]().WhereEq("slug", slug).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !taken {
			break
		}
		slug = fmt.Sprintf("%s-%d", base, n)
	}
	unit, _, err := model.FirstOrCreate[models.AdmissionUnit](r, db.Values{"slug": slug}, form.values())
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "admission_unit.created", "admission_unit", unit.ID, map[string]any{"name": unit.Title(), "subjects": unit.Subjects.V}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Unit added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	unit, err := model.FromRoute[models.AdmissionUnit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if message := form.checkSplit(); message != "" {
		return web.Invalid("split", message)
	}
	before := unit
	if err := model.Update(r, &unit, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "admission_unit.updated", "admission_unit", unit.ID, map[string]any{
		"from": map[string]any{"name": before.Title(), "subjects": before.Subjects.V, "tracks": before.Tracks.V, "link": before.Link, "active": before.Active},
		"to":   map[string]any{"name": unit.Title(), "subjects": unit.Subjects.V, "tracks": unit.Tracks.V, "link": unit.Link, "active": unit.Active},
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Unit saved.")

	return web.Back()
}

type PaperForm struct {
	Session    string `json:"session"`
	Title      string `json:"title"`
	Questions  int    `json:"questions"`
	SourceName string `json:"source_name"`
	Link       string `json:"link"`
	Hidden     bool   `json:"hidden"`
}

func (f *PaperForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Session, rule.When(f.Session != "", rule.Regex(`^20\d\d-\d\d$`))),
		rule.Field(&f.Title, rule.Max(200)),
		rule.Field(&f.Questions, rule.Between(0, 5000)),
		rule.Field(&f.SourceName, rule.Required, rule.Max(150)),
		rule.Field(&f.Link, rule.Required, rule.Max(700), rule.URLSchemes("https", "http")),
		rule.Field(&f.Hidden),
	)
}

func (f *PaperForm) values() db.Values {
	var questions *int
	if f.Questions > 0 {
		questions = &f.Questions
	}

	return db.Values{
		"session": text(f.Session), "title": text(f.Title), "questions": questions, "source_name": f.SourceName, "link": f.Link, "hidden": f.Hidden,
	}
}

func StorePaper(r *web.Request) *web.Response {
	unit, err := model.FromRoute[models.AdmissionUnit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PaperForm]()
	if err != nil {
		return web.Fail(err)
	}
	v := form.values()
	paper := models.AdmissionPaper{
		AdmissionUnitID: unit.ID, Session: text(form.Session), Title: text(form.Title), Questions: v["questions"].(*int),
		SourceName: form.SourceName, Link: form.Link, Hidden: form.Hidden,
	}
	if err := model.Create(r, &paper); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "admission_paper.created", "admission_paper", paper.ID, map[string]any{"unit": unit.Title(), "session": form.Session, "link": form.Link}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Past question link added.")

	return web.Back()
}

func UpdatePaper(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.AdmissionPaper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PaperForm]()
	if err != nil {
		return web.Fail(err)
	}
	before := paper
	if err := model.Update(r, &paper, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "admission_paper.updated", "admission_paper", paper.ID, map[string]any{
		"from": map[string]any{"session": before.Session, "link": before.Link, "hidden": before.Hidden},
		"to":   map[string]any{"session": paper.Session, "link": paper.Link, "hidden": paper.Hidden},
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Past question link saved.")

	return web.Back()
}
