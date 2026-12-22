// Package adminexams lets exam managers build mock and live exams from the question bank.
package adminexams

import (
	"fmt"
	"maps"
	"strconv"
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
	"app/catalog"
	"app/models"
)

// LocalTime is how the datetime-local field sends a time: Bangladesh time, without a zone.
const LocalTime = "2006-01-02T15:04"

type listedExam struct {
	models.Exam
	Sittings int `json:"sittings"`
}

type Filters struct {
	Search  string `json:"search"`
	Status  string `json:"status"`
	Kind    string `json:"kind"`
	TrackID int64  `json:"track_id"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Status, rule.When(f.Status != "", rule.In("draft", "open", "waiting", "running", "completed"))),
		rule.Field(&f.Kind, rule.When(f.Kind != "", rule.In(string(models.LiveExam), string(models.MockExam)))),
		rule.Field(&f.TrackID, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)

	query := model.Query[models.Exam]().
		With("track").
		WithCount("questions")
	search := strings.TrimSpace(filters.Search)
	if search != "" {
		like := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Exam]) *model.Builder[models.Exam] {
			return q.WhereLike("title", like, false).
				OrWhereLike("description", like, false).
				OrWhereRaw(`track_id in (
					select t.id from tracks t join levels l on l.id = t.level_id
					where t.name_en ilike ? or t.name_bn ilike ? or l.name_en ilike ? or l.name_bn ilike ?
				)`, like, like, like, like)
		})
	}
	if filters.Kind != "" {
		query = query.WhereEq("kind", filters.Kind)
	}
	if filters.TrackID != 0 {
		query = query.WhereEq("track_id", filters.TrackID)
	}
	switch filters.Status {
	case "draft":
		query = query.WhereEq("status", models.ExamDraft)
	case "open":
		query = query.WhereEq("status", models.ExamPublished).WhereEq("kind", models.MockExam)
	case "waiting":
		query = query.WhereEq("status", models.ExamPublished).
			WhereEq("kind", models.LiveExam).
			WhereGt("starts_at", now)
	case "running":
		query = query.WhereEq("status", models.ExamPublished).
			WhereEq("kind", models.LiveExam).
			WhereRaw("(starts_at is null or starts_at <= ?)", now).
			WhereRaw("(ends_at is null or ends_at > ?)", now)
	case "completed":
		query = query.WhereEq("status", models.ExamPublished).
			WhereEq("kind", models.LiveExam).
			WhereLe("ends_at", now)
	}

	exams, err := query.Latest("created_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(exams.Items()))
	for _, e := range exams.Items() {
		ids = append(ids, e.ID)
	}
	sittings, err := sittingCounts(r, ids)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := catalog.AllTracks(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Exams/Index", inertia.Props{
		"exams":   exams.WithQueryString().Map(func(e models.Exam) listedExam { return listedExam{Exam: e, Sittings: sittings[e.ID]} }),
		"filters": filters,
		"tracks":  tracks,
		"now":     now,
	})
}

func Create(r *web.Request) *web.Response {
	tracks, err := catalog.AllTracks(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Exams/Create", inertia.Props{"tracks": tracks})
}

type Details struct {
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Kind            string  `json:"kind"`
	TrackID         int64   `json:"track_id"`
	DurationMinutes int     `json:"duration_minutes"`
	NegativeMark    float64 `json:"negative_mark"`
	StartsAt        string  `json:"starts_at"`
	EndsAt          string  `json:"ends_at"`

	ShuffleQuestions bool `json:"shuffle_questions"`
	ShuffleOptions   bool `json:"shuffle_options"`
	// EntryMinutes is how long after the start students may still begin; 0 lets them begin until the end.
	EntryMinutes int  `json:"entry_minutes"`
	OneDevice    bool `json:"one_device"`
}

func (f *Details) Rules() validation.Rules {
	return validation.For(f, f.fields()...)
}

func (f *Details) fields() []validation.FieldRules {
	live := f.Kind == string(models.LiveExam)

	return []validation.FieldRules{
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Kind, rule.Required, rule.In(string(models.MockExam), string(models.LiveExam))),
		rule.Field(&f.TrackID, rule.When(f.TrackID != 0, model.Exists[models.Track]())),
		rule.Field(&f.DurationMinutes, rule.Required, rule.Between(5, 300)),
		rule.Field(&f.NegativeMark, rule.Between(0, 1)),
		rule.Field(&f.StartsAt, rule.When(live, rule.Required), rule.When(f.StartsAt != "", rule.DateFormat(LocalTime))),
		rule.Field(&f.EndsAt, rule.When(live, rule.Required), rule.When(f.EndsAt != "", rule.DateFormat(LocalTime))),
		rule.Field(&f.EntryMinutes, rule.Between(0, 600)),
	}
}

// values turns the form into columns, checking that a live exam's window is long enough to sit it.
func (f *Details) values() (db.Values, *web.Response) {
	starts, ends := parseLocal(f.StartsAt), parseLocal(f.EndsAt)
	if starts != nil && ends != nil && ends.Sub(*starts) < time.Duration(f.DurationMinutes)*time.Minute {
		return nil, web.Invalid("ends_at", "The exam must stay open at least as long as its duration.")
	}

	values := db.Values{
		"title":             f.Title,
		"description":       nilIfEmpty(f.Description),
		"kind":              f.Kind,
		"track_id":          nil,
		"duration_minutes":  f.DurationMinutes,
		"negative_mark":     f.NegativeMark,
		"starts_at":         starts,
		"ends_at":           ends,
		"shuffle_questions": f.ShuffleQuestions,
		"shuffle_options":   f.ShuffleOptions,
		"entry_minutes":     nil,
		"one_device":        f.OneDevice,
	}
	if f.TrackID != 0 {
		values["track_id"] = f.TrackID
	}
	if f.EntryMinutes > 0 {
		values["entry_minutes"] = f.EntryMinutes
	}

	return values, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Details]()
	if err != nil {
		return web.Fail(err)
	}
	values, invalid := form.values()
	if invalid != nil {
		return invalid
	}
	exam := models.Exam{Status: models.ExamDraft, CreatedBy: &models.CurrentUser(r).ID}
	form.fill(&exam, values)
	if err := model.Create(r, &exam); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "exam.created", "exam", exam.ID, map[string]any{"title": exam.Title}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exam saved as a draft. Now add its questions.")

	return web.RedirectRoute("admin.exams.edit", "exam", exam.ID)
}

type examQuestion struct {
	ID         int64  `json:"id"`
	Position   int    `json:"position"`
	QuestionID int64  `json:"question_id"`
	Stem       string `json:"stem"`
	Subject    string `json:"subject"`
	Chapter    string `json:"chapter"`
	Difficulty int    `json:"difficulty"`
	Status     string `json:"status"`
}

func Show(r *web.Request) *web.Response {
	exam, err := model.Query[models.Exam]().With("track").WithCount("questions").FromRoute(r, "exam")
	if err != nil {
		return web.Fail(err)
	}
	questions, err := examQuestions(r, exam.ID)
	if err != nil {
		return web.Fail(err)
	}
	sittings, err := sittingCounts(r, []int64{exam.ID})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Exams/Show", inertia.Props{
		"exam":      exam,
		"questions": questions,
		"sittings":  sittings[exam.ID],
		"now":       date.Now(r),
	})
}

func Edit(r *web.Request) *web.Response {
	exam, err := model.Query[models.Exam]().With("track").FromRoute(r, "exam")
	if err != nil {
		return web.Fail(err)
	}

	questions, err := examQuestions(r, exam.ID)
	if err != nil {
		return web.Fail(err)
	}

	tracks, err := catalog.AllTracks(r)
	if err != nil {
		return web.Fail(err)
	}

	subjects := []models.Subject{}
	q := model.Query[models.Subject]().OrderBy("sort").OrderBy("id")
	if exam.TrackID != nil {
		q = q.WhereIn("id", db.Table("subject_track").WhereEq("track_id", *exam.TrackID).Select("subject_id"))
	}
	subjects, err = q.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := catalog.SubjectChapters(r, subjectIDs(subjects))
	if err != nil {
		return web.Fail(err)
	}

	sittings, err := sittingCounts(r, []int64{exam.ID})
	if err != nil {
		return web.Fail(err)
	}

	results, err := examSittings(r, exam.ID)
	if err != nil {
		return web.Fail(err)
	}

	find, err := r.Query[Find]()
	if err != nil {
		return web.Fail(err)
	}
	found := []examQuestion{}
	if find.Search != "" {
		found, err = search(r, exam.ID, subjectIDs(subjects), find.Search)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Admin/Exams/Edit", inertia.Props{
		"search":    find.Search,
		"found":     found,
		"exam":      exam,
		"starts_at": formatLocal(exam.StartsAt),
		"ends_at":   formatLocal(exam.EndsAt),
		"questions": questions,
		"tracks":    tracks,
		"subjects":  subjects,
		"chapters":  chapters,
		"sittings":  sittings[exam.ID],
		"results":   results,
		"ended":     exam.EndsAt != nil && !date.Now(r).Before(*exam.EndsAt),
	})
}

func examQuestions(r *web.Request, examID int64) ([]examQuestion, error) {
	return db.Select[examQuestion](r, `select eq.id, eq.position, q.id as question_id, q.stem, s.name_en as subject,
			c.name as chapter, q.difficulty, q.status
		from exam_questions eq
		join questions q on q.id = eq.question_id
		join subjects s on s.id = q.subject_id
		join chapters c on c.id = q.chapter_id
		where eq.exam_id = ? order by eq.position, eq.id`, examID)
}

type Find struct {
	Search string `json:"search"`
}

// search finds published MCQs of the exam's subjects by their text or number that are not in the exam yet.
func search(r *web.Request, examID int64, subjects []int64, text string) ([]examQuestion, error) {
	id, _ := strconv.ParseInt(strings.TrimPrefix(strings.TrimSpace(text), "#"), 10, 64)

	return db.Select[examQuestion](r, `select 0 as id, 0 as position, q.id as question_id, q.stem, s.name_en as subject,
			c.name as chapter, q.difficulty, q.status
		from questions q
		join subjects s on s.id = q.subject_id
		join chapters c on c.id = q.chapter_id
		where q.status = ? and q.type = ? and q.subject_id = any(?)
			and (q.id = ? or q.stem ilike ?)
			and not exists (select 1 from exam_questions eq where eq.exam_id = ? and eq.question_id = q.id)
		order by q.id desc limit 30`,
		models.Published, models.MCQ, subjects, id, "%"+text+"%", examID)
}

type Change struct {
	Details
	Status string `json:"status"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f, append(f.fields(),
		rule.Field(&f.Status, rule.Required, rule.In(string(models.ExamDraft), string(models.ExamPublished))),
	)...)
}

func Update(r *web.Request) *web.Response {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	values, invalid := form.values()
	if invalid != nil {
		return invalid
	}
	values["status"] = form.Status

	if form.Status == string(models.ExamPublished) {
		count, err := model.Query[models.ExamQuestion]().WhereEq("exam_id", exam.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if count == 0 {
			return web.Invalid("status", "Add at least one question before publishing.")
		}
	}

	was := exam.Status
	before := fairPlay(&exam)
	if err := model.Update(r, &exam, values); err != nil {
		return web.Fail(err)
	}
	changes := map[string]any{"status": map[string]any{"from": was, "to": exam.Status}}
	if after := fairPlay(&exam); !maps.Equal(before, after) {
		changes["fair_play"] = map[string]any{"from": before, "to": after}
	}
	if err := actions.Audit(r, "exam.updated", "exam", exam.ID, changes); err != nil {
		return web.Fail(err)
	}
	if was != models.ExamPublished && exam.Status == models.ExamPublished && exam.Kind == models.LiveExam {
		if err := announce(r, &exam); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Exam saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return web.Fail(err)
	}

	sittings, err := sittingCounts(r, []int64{exam.ID})
	if err != nil {
		return web.Fail(err)
	}
	if sittings[exam.ID] > 0 {
		inertia.Flash(r, "toast", "Students have already sat this exam, so it stays. Move it back to draft to hide it.")
		return web.Back()
	}

	if err := model.Delete(r, &exam); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "exam.deleted", "exam", exam.ID, map[string]any{"title": exam.Title}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exam deleted.")

	return web.RedirectRoute("admin.exams.index")
}

// announce posts a notice for a newly published live exam, for its level or for everyone.
func announce(r *web.Request, exam *models.Exam) error {
	var level *string
	if exam.TrackID != nil {
		track, err := model.Query[models.Track]().With("level").Find(r, *exam.TrackID)
		if err != nil {
			return err
		}
		if track.Level != nil {
			level = &track.Level.Slug
		}
	}

	body := "A live exam is coming up."
	if exam.StartsAt != nil {
		body = "Live exam on " + exam.StartsAt.In(actions.Dhaka).Format("2 January at 3:04 PM") +
			". Everyone sits it at the same time, and ranks open when it ends."
	}
	link := fmt.Sprintf("/exams/%d", exam.ID)
	by := models.CurrentUser(r).ID

	return model.Create(r, &models.Notice{Title: exam.Title, Body: body, Link: &link, Level: level, PublishedAt: new(date.Now(r)), CreatedBy: &by})
}

func (f *Details) fill(exam *models.Exam, values db.Values) {
	exam.Title = f.Title
	if f.Description != "" {
		exam.Description = &f.Description
	}
	exam.Kind = models.ExamKind(f.Kind)
	if f.TrackID != 0 {
		exam.TrackID = &f.TrackID
	}
	exam.DurationMinutes = f.DurationMinutes
	exam.NegativeMark = f.NegativeMark
	exam.StartsAt, _ = values["starts_at"].(*time.Time)
	exam.EndsAt, _ = values["ends_at"].(*time.Time)
	exam.ShuffleQuestions, exam.ShuffleOptions, exam.OneDevice = f.ShuffleQuestions, f.ShuffleOptions, f.OneDevice
	if f.EntryMinutes > 0 {
		exam.EntryMinutes = &f.EntryMinutes
	}
}

// fairPlay is the exam's fair-play settings, as the audit log records them.
func fairPlay(e *models.Exam) map[string]any {
	entry := 0
	if e.EntryMinutes != nil {
		entry = *e.EntryMinutes
	}

	return map[string]any{
		"shuffle_questions": e.ShuffleQuestions, "shuffle_options": e.ShuffleOptions, "entry_minutes": entry, "one_device": e.OneDevice,
	}
}

type sittingRow struct {
	UserID      int64      `json:"user_id" db:"user_id"`
	Name        string     `json:"name" db:"name"`
	Contact     *string    `json:"contact" db:"contact"`
	StartedAt   time.Time  `json:"started_at" db:"started_at"`
	SubmittedAt *time.Time `json:"submitted_at" db:"submitted_at"`
	Score       float64    `json:"score" db:"score"`
	Correct     int        `json:"correct" db:"correct"`
	Wrong       int        `json:"wrong" db:"wrong"`
	Exits       int        `json:"exits" db:"exits"`
}

// examSittings lists every student's sitting with their score and how often they left the exam screen.
func examSittings(r *web.Request, examID int64) ([]sittingRow, error) {
	return db.Select[sittingRow](r, `select a.user_id, u.name, coalesce(u.phone, u.email) as contact, a.started_at, a.submitted_at,
			a.score, a.correct, a.wrong, a.exits
		from attempts a join users u on u.id = a.user_id
		where a.exam_id = ?
		order by a.submitted_at is null, a.score desc, a.submitted_at - a.started_at asc
		limit 500`, examID)
}

func sittingCounts(r *web.Request, ids []int64) (map[int64]int, error) {
	counts := map[int64]int{}
	if len(ids) == 0 {
		return counts, nil
	}

	type row struct {
		ExamID int64 `db:"exam_id"`
		N      int   `db:"n"`
	}
	rows, err := db.Select[row](r, `select exam_id, cast(count(*) as integer) as n from attempts where exam_id = any(?) group by exam_id`, ids)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.ExamID] = row.N
	}

	return counts, nil
}

func parseLocal(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.ParseInLocation(LocalTime, s, actions.Dhaka)
	if err != nil {
		return nil
	}

	return &t
}

func formatLocal(t *time.Time) string {
	if t == nil {
		return ""
	}

	return t.In(actions.Dhaka).Format(LocalTime)
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}

	return s
}

func subjectIDs(subjects []models.Subject) []int64 {
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}

	return ids
}
