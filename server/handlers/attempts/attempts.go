package attempts

import (
	"errors"
	"fmt"
	"strings"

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

	track, subjects, err := catalog.TrackSubjects(r, *user.Track)
	if err != nil {
		return web.Fail(err)
	}

	chapters, err := catalog.SubjectChapters(r, subjectIDs(subjects))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Attempts/Create", inertia.Props{
		"track":    track,
		"subjects": subjects,
		"chapters": chapters,
	})
}

type NewAttempt struct {
	Mode       string  `json:"mode"`
	SubjectIDs []int64 `json:"subject_ids"`
	ChapterIDs []int64 `json:"chapter_ids"`
	Count      int     `json:"count"`
	Minutes    int     `json:"minutes"`
	Negative   bool    `json:"negative"`
}

func (f *NewAttempt) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mode, rule.Required, rule.In("practice", "mock")),
		rule.Field(&f.SubjectIDs, rule.Required, rule.Max(12), rule.Each(model.Exists[models.Subject]())),
		rule.Field(&f.ChapterIDs, rule.Max(60), rule.Each(model.Exists[models.Chapter]())),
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

	subjects, err := model.Query[models.Subject]().WhereIn("id", form.SubjectIDs).OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	in := actions.NewAttempt{
		Mode:       models.AttemptMode(form.Mode),
		SubjectIDs: form.SubjectIDs,
		ChapterIDs: form.ChapterIDs,
		Count:      form.Count,
		Minutes:    form.Minutes,
		Title:      title(form, subjects),
	}

	track, err := model.Query[models.Track]().WhereEq("slug", *user.Track).First(r)
	if err == nil {
		in.TrackID = &track.ID
		if form.Mode == "mock" && form.Negative {
			in.NegativeMark = track.NegativeMark
			if in.NegativeMark == 0 {
				in.NegativeMark = 0.25
			}
		}
	}

	attempt, err := actions.StartAttempt(r, user, in)
	if errors.Is(err, actions.ErrNoQuestions) {
		return web.Invalid("subject_ids", "There are no questions for this selection yet. Pick other chapters.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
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

	answers, err := model.Query[models.AttemptAnswer]().
		WhereEq("attempt_id", attempt.ID).
		WithQuery("question.options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		With("question.chapter").
		OrderBy("position").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Attempts/Show", inertia.Props{
		"attempt":   attempt,
		"questions": Sheet(&attempt, answers),
		"now":       date.Now(r),
		"reasons":   models.ReportReasons,
	})
}

type SheetOption struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	IsCorrect *bool  `json:"is_correct,omitempty"`
}

type SheetQuestion struct {
	ID          int64         `json:"id"`
	Position    int           `json:"position"`
	Stem        string        `json:"stem"`
	Chapter     string        `json:"chapter"`
	Options     []SheetOption `json:"options"`
	Chosen      *int64        `json:"chosen"`
	IsCorrect   *bool         `json:"is_correct,omitempty"`
	Explanation *string       `json:"explanation,omitempty"`
}

// Sheet hides answer keys until the student may see them: after each practice answer, or after a mock is submitted.
func Sheet(attempt *models.Attempt, answers []models.AttemptAnswer) []SheetQuestion {
	sheet := make([]SheetQuestion, 0, len(answers))
	for _, a := range answers {
		q := a.Question
		reveal := attempt.IsFinished() || (attempt.Mode == models.Practice && a.OptionID != nil)

		item := SheetQuestion{ID: q.ID, Position: a.Position, Stem: q.Stem, Chosen: a.OptionID}
		if q.Chapter != nil {
			item.Chapter = q.Chapter.Name
		}
		for _, o := range q.Options {
			opt := SheetOption{ID: o.ID, Text: o.Text}
			if reveal {
				opt.IsCorrect = &o.IsCorrect
			}
			item.Options = append(item.Options, opt)
		}
		if reveal {
			item.IsCorrect = a.IsCorrect
			item.Explanation = q.Explanation
		}
		sheet = append(sheet, item)
	}

	return sheet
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

	return fmt.Sprintf("%s: %s", kind, label)
}

func subjectIDs(subjects []models.Subject) []int64 {
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}

	return ids
}
