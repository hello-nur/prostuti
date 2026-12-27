// Package admission is where HSC and admission students prepare for university: the units, each unit's practice, past
// papers and mock test, and the calendar of admission tests. It is in Bangla only.
package admission

import (
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/settings"
)

// maxQuestions is the longest mock test a student can build.
const maxQuestions = 100

// listedUnit is a unit on the list, with whether it tests what the student's group studies.
type listedUnit struct {
	models.AdmissionUnit
	SubjectNames []string `json:"subject_names"`
	Fits         bool     `json:"fits"`
	Papers       int      `json:"papers_count"`
}

// Index lists the units and the admission tests ahead.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	units, err := model.Query[models.AdmissionUnit]().WhereEq("active", true).OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := model.Query[models.Subject]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	names := map[string]string{}
	for _, s := range subjects {
		names[s.Slug] = s.NameBn
	}
	counts, err := db.Select[struct {
		AdmissionUnitID int64
		N               int
	}](r, `select admission_unit_id, cast(count(*) as integer) as n from admission_papers where not hidden group by 1`)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]listedUnit, len(units))
	for i, u := range units {
		list[i] = listedUnit{AdmissionUnit: u, Fits: slices.Contains(u.Tracks.V, user.TrackSlug()), SubjectNames: []string{}}
		for _, slug := range u.Subjects.V {
			if name := names[slug]; name != "" {
				list[i].SubjectNames = append(list[i].SubjectNames, name)
			}
		}
		for _, c := range counts {
			if c.AdmissionUnitID == u.ID {
				list[i].Papers = c.N
			}
		}
	}
	exams, err := exams(r, user.ID, 0)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admission/Index", inertia.Props{
		"units": list, "exams": exams, "today": actions.Today(r).Format(time.DateOnly), "details": cfg.Public.Circulars.On,
	})
}

// exams are the admission tests on the calendar, for one unit when unitID is not 0.
func exams(r *web.Request, userID, unitID int64) ([]actions.CalendarExam, error) {
	list, err := actions.ExamCalendar(r, userID, "")
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(list, func(e actions.CalendarExam) bool {
		return e.Kind != models.CircularAdmission || unitID != 0 && (e.AdmissionUnitID == nil || *e.AdmissionUnitID != unitID)
	}), nil
}

func openUnit(r *web.Request) (models.AdmissionUnit, error) {
	return model.Query[models.AdmissionUnit]().WhereEq("active", true).WhereEq("slug", r.PathValue("unit")).First(r)
}

// ownPaper is a whole past paper of the unit that students can sit on this site.
type ownPaper struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Year  *int   `json:"year"`
}

// Show is one unit: practice by subject, past papers and the mock test builder.
func Show(r *web.Request) *web.Response {
	unit, err := openUnit(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	subjects, err := catalog.AdmissionSubjects(r, unit)
	if err != nil {
		return web.Fail(err)
	}
	var chapters []int64
	for _, s := range subjects {
		for _, c := range s.Chapters {
			chapters = append(chapters, c.ID)
		}
	}
	mastery, err := actions.ChapterLevels(r, user.ID, chapters)
	if err != nil {
		return web.Fail(err)
	}
	links, err := model.Query[models.AdmissionPaper]().WhereEq("admission_unit_id", unit.ID).WhereEq("hidden", false).
		OrderByRaw("session desc nulls last, id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	q := actions.OpenPapers("").With("subject").WhereRaw("lower(institution) = ?", strings.ToLower(unit.Institution))
	if unit.Unit != nil {
		q = q.WhereRaw("lower(unit) = ?", strings.ToLower(*unit.Unit))
	}
	papers, err := q.OrderByRaw("year desc nulls last, id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	own := make([]ownPaper, len(papers))
	for i, p := range papers {
		_, title := actions.PaperName(p)
		own[i] = ownPaper{ID: p.ID, Title: title, Year: p.Year}
	}
	exams, err := exams(r, user.ID, unit.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admission/Show", inertia.Props{
		"unit": unit, "fits": slices.Contains(unit.Tracks.V, user.TrackSlug()), "subjects": subjects, "mastery": mastery,
		"links": links, "papers": own, "exams": exams, "today": actions.Today(r).Format(time.DateOnly), "max": maxQuestions,
	})
}

// NewSet is a practice set on one subject, or a mock test on several with a count for each.
type NewSet struct {
	Mode         string                `json:"mode"`
	Parts        []models.TemplatePart `json:"parts"`
	Minutes      int                   `json:"minutes"`
	NegativeMark float64               `json:"negative_mark"`
}

func (f *NewSet) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mode, rule.Required, rule.In(string(models.Practice), string(models.Mock))),
		rule.Field(&f.Parts, rule.Required, rule.Max(12)),
		rule.Field(&f.Minutes, rule.When(f.Mode == string(models.Mock), rule.Required, rule.Between(5, 180))),
		rule.Field(&f.NegativeMark, rule.Between(0.0, 1.0)),
	)
}

// check says what is wrong with the subjects, chapters and counts, or "".
func (f *NewSet) check(subjects []catalog.AdmissionSubject) string {
	total := 0
	var seen []int64
	for _, p := range f.Parts {
		i := slices.IndexFunc(subjects, func(s catalog.AdmissionSubject) bool { return s.ID == p.SubjectID })
		if i < 0 || slices.Contains(seen, p.SubjectID) {
			return "এই ইউনিটের বিষয় থেকে বেছে নাও, প্রতিটি একবার।"
		}
		for _, id := range p.ChapterIDs {
			if !slices.ContainsFunc(subjects[i].Chapters, func(c models.Chapter) bool { return c.ID == id }) {
				return "অধ্যায়টি এই বিষয়ের নয়।"
			}
		}
		if p.Count < 1 {
			return "প্রতিটি বিষয়ে অন্তত 1টি প্রশ্ন দাও।"
		}
		seen = append(seen, p.SubjectID)
		total += p.Count
	}
	if f.Mode == string(models.Practice) && len(f.Parts) != 1 {
		return "অনুশীলনের জন্য একটি বিষয় বেছে নাও।"
	}
	if total > maxQuestions {
		return "এক পরীক্ষায় সর্বোচ্চ 100টি প্রশ্ন নেওয়া যায়।"
	}

	return ""
}

// Store starts a practice set or a mock test on the unit's subjects.
func Store(r *web.Request) *web.Response {
	unit, err := openUnit(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewSet]()
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := catalog.AdmissionSubjects(r, unit)
	if err != nil {
		return web.Fail(err)
	}
	if message := form.check(subjects); message != "" {
		return web.Invalid("parts", message)
	}

	user := models.CurrentUser(r)
	in := actions.NewAttempt{Mode: models.AttemptMode(form.Mode), Version: models.BanglaVersion, Title: unit.Title() + ": মক টেস্ট", BankOnly: unit.BankOnly()}
	if track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(r); err == nil {
		in.TrackID = &track.ID
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if in.Mode == models.Practice {
		part := form.Parts[0]
		in.SubjectIDs, in.ChapterIDs, in.Count = []int64{part.SubjectID}, part.ChapterIDs, part.Count
		i := slices.IndexFunc(subjects, func(s catalog.AdmissionSubject) bool { return s.ID == part.SubjectID })
		in.Title = unit.Title() + ": " + subjects[i].Name
	} else {
		in.Minutes, in.NegativeMark = form.Minutes, form.NegativeMark
		in.Template = &models.MockTemplate{Distribution: db.JSON[[]models.TemplatePart]{V: form.Parts}}
	}
	attempt, err := actions.StartAttempt(r, user, in)
	if errors.Is(err, actions.ErrNoQuestions) {
		return web.Invalid("parts", "এই বাছাইয়ে এখনো প্রশ্ন নেই। অন্য বিষয় বা অধ্যায় বেছে নাও।")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}
