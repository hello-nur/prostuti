package attempts

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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
	attempts, err := model.Query[models.Attempt]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Attempts/Index", inertia.Props{"attempts": attempts})
}

// Create shows the mock test builder for the student's track.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	track, subjects, err := catalog.TrackSubjects(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}

	chapters, err := catalog.SubjectChapters(r, subjectIDs(subjects))
	if err != nil {
		return web.Fail(err)
	}

	topics, err := model.Query[models.Topic]().
		WhereIn("chapter_id", chapterIDs(chapters)).
		WithCountQuery("questions", func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
			return q.WhereEq("status", models.Published).WhereEq("type", models.MCQ)
		}).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Attempts/Create", inertia.Props{
		"track":    track,
		"subjects": subjects,
		"chapters": chapters,
		"topics":   topics,
		"boards":   models.Boards,
	})
}

type NewAttempt struct {
	Mode       string  `json:"mode"`
	SubjectIDs []int64 `json:"subject_ids"`
	ChapterIDs []int64 `json:"chapter_ids"`
	TopicIDs   []int64 `json:"topic_ids"`
	Difficulty int     `json:"difficulty"`
	Board      string  `json:"board"`
	Year       int     `json:"year"`
	Count      int     `json:"count"`
	Minutes    int     `json:"minutes"`
	Negative   bool    `json:"negative"`
}

func (f *NewAttempt) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mode, rule.Required, rule.In("practice", "mock")),
		rule.Field(&f.SubjectIDs, rule.Required, rule.Max(12), rule.Each(model.Exists[models.Subject]())),
		rule.Field(&f.ChapterIDs, rule.Max(60), rule.Each(model.Exists[models.Chapter]())),
		rule.Field(&f.TopicIDs, rule.Max(60), rule.Each(model.Exists[models.Topic]())),
		rule.Field(&f.Difficulty, rule.Between(0, 5)),
		rule.Field(&f.Board, rule.When(f.Board != "", rule.In(models.Boards...))),
		rule.Field(&f.Year, rule.When(f.Year != 0, rule.Between(1990, 2100))),
		rule.Field(&f.Count, rule.Required, rule.Between(5, 100)),
		rule.Field(&f.Minutes, rule.When(f.Mode == "mock", rule.Required, rule.Between(5, 180))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewAttempt]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	attempt, err := Start(r, user, form)
	if errors.Is(err, actions.ErrNoQuestions) {
		return web.Invalid("subject_ids", "There are no questions for this selection yet. Pick other chapters.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}

// Start turns the builder form into a practice set or mock test, with the student's group's negative marking.
func Start(r *web.Request, user *models.User, form NewAttempt) (*models.Attempt, error) {
	subjects, err := model.Query[models.Subject]().WhereIn("id", form.SubjectIDs).OrderBy("sort").Get(r)
	if err != nil {
		return nil, err
	}

	in := actions.NewAttempt{
		Mode:       models.AttemptMode(form.Mode),
		SubjectIDs: form.SubjectIDs,
		ChapterIDs: form.ChapterIDs,
		TopicIDs:   form.TopicIDs,
		Difficulty: form.Difficulty,
		Board:      form.Board,
		Year:       form.Year,
		Count:      form.Count,
		Minutes:    form.Minutes,
		Title:      title(form, subjects),
	}

	if user.HasProfile() {
		track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(r)
		if err == nil {
			in.TrackID = &track.ID
			if form.Mode == "mock" && form.Negative {
				in.NegativeMark = track.NegativeMark
				if in.NegativeMark == 0 {
					in.NegativeMark = 0.25
				}
			}
		}
	}

	return actions.StartAttempt(r, user, in)
}

func Show(r *web.Request) *web.Response {
	attempt, err := model.FromRoute[models.Attempt](r, "attempt")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewAttempt(&attempt)); err != nil {
		return web.Fail(err)
	}

	if !attempt.IsFinished() && attempt.IsExpired(date.Now(r)) {
		if err := actions.Submit(r, &attempt); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.CheckDevice(&attempt, actions.DeviceID(r)); err != nil {
		return web.RedirectRoute("exams.show", "exam", *attempt.ExamID)
	}

	answers, err := catalog.SheetAnswers(r, attempt.ID)
	if err != nil {
		return web.Fail(err)
	}
	sheet, err := catalog.Sheet(r, &attempt, answers)
	if err != nil {
		return web.Fail(err)
	}

	var exam *examInfo
	if attempt.ExamID != nil {
		e, err := model.Find[models.Exam](r, *attempt.ExamID)
		if err != nil {
			return web.Fail(err)
		}
		open := e.ResultsOpen(date.Now(r))
		exam = &examInfo{ID: e.ID, Kind: e.Kind, EndsAt: e.EndsAt, ResultsOpen: open, MeritOpen: e.MeritOpen()}
		catalog.HideScore(&attempt, open)
	}

	return inertia.Render("Attempts/Show", inertia.Props{
		"exam":      exam,
		"attempt":   attempt,
		"questions": sheet,
		"now":       date.Now(r),
		"reasons":   models.ReportReasons,
	})
}

// examInfo tells the test page that this is an exam sitting, and when its answers and ranks open.
type examInfo struct {
	ID          int64           `json:"id"`
	Kind        models.ExamKind `json:"kind"`
	EndsAt      *time.Time      `json:"ends_at"`
	ResultsOpen bool            `json:"results_open"`
	MeritOpen   bool            `json:"merit_open"`
}

func title(form NewAttempt, subjects []models.Subject) string {
	names := make([]string, 0, len(subjects))
	for _, s := range subjects {
		names = append(names, s.NameEn)
	}

	kind := "Practice"
	if form.Mode == "mock" {
		kind = "Mock test"
	}

	label := strings.Join(names, ", ")
	if len(names) > 3 {
		label = fmt.Sprintf("%s and %d more", strings.Join(names[:2], ", "), len(names)-2)
	}
	var from []string
	if form.Board != "" {
		from = append(from, form.Board+" board")
	}
	if form.Year != 0 {
		from = append(from, fmt.Sprint(form.Year))
	}
	if len(from) > 0 {
		label += " (" + strings.Join(from, " ") + ")"
	}

	return fmt.Sprintf("%s: %s", kind, label)
}

func subjectIDs(subjects []models.Subject) []int64 {
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}

	return ids
}

func chapterIDs(chapters []models.Chapter) []int64 {
	ids := make([]int64, len(chapters))
	for i, c := range chapters {
		ids[i] = c.ID
	}

	return ids
}
