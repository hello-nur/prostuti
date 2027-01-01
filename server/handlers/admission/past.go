package admission

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

// pastNames are the tests behind a unit whose past questions carry another name than the unit's own institution. MBBS and
// BDS had a test each until 2025-26, and the Armed Forces Medical College's asks from the same books.
var pastNames = map[string][]string{"medical": {"MBBS", "BDS", "AFMC"}}

// mixedCount is how many questions a set from all years of a test has.
const mixedCount = 30

// pastYear is how many real questions of one test and session the site has. Year is the first year of the session.
type pastYear struct {
	Exam  string `json:"exam"`
	Year  int    `json:"year"`
	Count int    `json:"count"`
}

// pastExams are the names a unit's past questions carry, and their unit when they name one.
func pastExams(unit models.AdmissionUnit) ([]string, string) {
	if names := pastNames[unit.Slug]; names != nil {
		return names, ""
	}
	if unit.Unit != nil {
		return []string{unit.Institution}, *unit.Unit
	}

	return []string{unit.Institution}, ""
}

// pastQuestions counts the published questions that came in the unit's real tests, by test and session, the newest first.
func pastQuestions(r *web.Request, unit models.AdmissionUnit, subjects []catalog.AdmissionSubject) ([]pastYear, error) {
	names, part := pastExams(unit)
	lower := make([]string, len(names))
	for i, name := range names {
		lower[i] = strings.ToLower(name)
	}
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}
	rows, err := db.Select[pastYear](r, `select min(s.institution) as exam, s.year, cast(count(distinct q.id) as integer) as count
		from question_sources s join questions q on q.id = s.question_id
		where q.status = ? and q.origin <> ? and q.type = any(?) and q.subject_id = any(?) and s.year is not null
			and lower(s.institution) = any(?) and (cast(? as text) = '' or lower(s.unit) = lower(?)) and `+models.VersionSQL("q")+`
		group by lower(s.institution), s.year order by s.year desc`,
		models.Published, models.FromAI, models.AutoTypes, ids, lower, part, part, models.BanglaVersion)
	if err != nil {
		return nil, err
	}
	// The tests keep the order of their names, each with its newest year first.
	slices.SortStableFunc(rows, func(a, b pastYear) int {
		return slices.Index(lower, strings.ToLower(a.Exam)) - slices.Index(lower, strings.ToLower(b.Exam))
	})

	return append([]pastYear{}, rows...), nil
}

// NewPast asks for the real questions of one test, of one session or, when year is 0, mixed from all of them.
type NewPast struct {
	Exam string `json:"exam"`
	Year int    `json:"year"`
}

func (f *NewPast) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Exam, rule.Required, rule.Max(100)), rule.Field(&f.Year, rule.Between(0, 2100)))
}

// StorePast starts practice on questions that came in the unit's real tests.
func StorePast(r *web.Request) *web.Response {
	unit, err := openUnit(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewPast]()
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := catalog.AdmissionSubjects(r, unit)
	if err != nil {
		return web.Fail(err)
	}
	names, part := pastExams(unit)
	i := slices.IndexFunc(names, func(name string) bool { return strings.EqualFold(name, form.Exam) })
	if i < 0 {
		return web.Invalid("parts", "এই ইউনিটের পরীক্ষা থেকে বেছে নাও।")
	}
	in := actions.NewAttempt{
		Mode: models.Practice, Version: models.BanglaVersion, BankOnly: true, Count: mixedCount,
		Institution: names[i], Unit: part, Year: form.Year, Title: unit.Title() + ": " + names[i] + " এর আসল প্রশ্ন",
	}
	if form.Year != 0 {
		in.Count = maxQuestions
		in.Title = unit.Title() + ": " + names[i] + " " + session(form.Year) + " এর আসল প্রশ্ন"
	}
	for _, s := range subjects {
		in.SubjectIDs = append(in.SubjectIDs, s.ID)
	}

	return begin(r, in)
}

// session is the school year that starts in year, such as 2020-21.
func session(year int) string {
	return strconv.Itoa(year) + "-" + strconv.Itoa(year + 1)[2:]
}
