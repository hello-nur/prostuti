package attempts

import (
	"errors"
	"fmt"
	"slices"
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
	"app/handlers/aipractice"
	"app/lang"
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

	list := attempts.Items()
	titles := make([]*string, len(list))
	for i := range list {
		titles[i] = &list[i].Title
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), titles...); err != nil {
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
			if user.BankOnly() {
				q = q.WhereNe("origin", models.FromAI)
			}

			return models.InVersion(q.WhereEq("status", models.Published).WhereEq("type", models.MCQ), user.Version())
		}).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	templates, err := Templates(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Attempts/Create", inertia.Props{
		"templates": templates,
		"track":     track,
		"subjects":  subjects,
		"chapters":  chapters,
		"topics":    topics,
		"boards":    models.Boards,
		"category":  trackCategory(track.Slug),
		"mostAI":    aipractice.MostQuestions,
		"bankOnly":  user.BankOnly(),
	})
}

// trackCategory maps a track slug to its category for the test builder UI.
func trackCategory(slug string) string {
	switch {
	case strings.HasPrefix(slug, "class-") || slug == "primary" || slug == "ebtedayi" || slug == "dakhil" || slug == "alim":
		return "school"
	case slices.ContainsFunc([]string{"ssc-", "hsc-", "diploma-", "o-level-", "a-level-"}, func(p string) bool { return strings.HasPrefix(slug, p) }):
		return "board"
	case strings.HasPrefix(slug, "du-") || slug == "engg" || slug == "med" || strings.HasPrefix(slug, "gst-") || slug == "agri" || slug == "iba":
		return "admission"
	case strings.HasPrefix(slug, "job-"):
		return "job"
	case strings.HasPrefix(slug, "ielts-"):
		return "ielts"
	case strings.HasPrefix(slug, "english-"):
		return "english"
	default:
		return "none"
	}
}

type NewAttempt struct {
	Mode       string  `json:"mode"`
	Source     string  `json:"source"`
	SubjectIDs []int64 `json:"subject_ids"`
	ChapterIDs []int64 `json:"chapter_ids"`
	TopicIDs   []int64 `json:"topic_ids"`
	// AI mode: chapters to write fresh questions for, spread across the requested count.
	AIChapterIDs []int64 `json:"ai_chapter_ids"`
	AILanguage   string  `json:"ai_language"`
	Difficulty   int     `json:"difficulty"`
	Board        string  `json:"board"`
	Year         int     `json:"year"`
	Count        int     `json:"count"`
	Minutes      int     `json:"minutes"`
	Negative     bool    `json:"negative"`
	// TemplateID starts a ready-made mock test with the template's subjects, counts, time and marking.
	TemplateID int64 `json:"template_id"`
}

func (f *NewAttempt) Rules() validation.Rules {
	source := f.Source
	if source == "" {
		source = "system"
	}
	most := 100
	if source == "ai" && f.TemplateID == 0 {
		most = aipractice.MostQuestions
	}
	return validation.For(f,
		rule.Field(&f.Mode, rule.When(f.TemplateID == 0, rule.Required, rule.In("practice", "mock"))),
		rule.Field(&f.Source, rule.When(source != "", rule.In("system", "ai"))),
		rule.Field(&f.SubjectIDs, rule.When(source == "system" && f.TemplateID == 0, rule.Required), rule.Max(12), rule.Each(model.Exists[models.Subject]())),
		rule.Field(&f.ChapterIDs, rule.Max(60), rule.Each(model.Exists[models.Chapter]())),
		rule.Field(&f.TopicIDs, rule.Max(60), rule.Each(model.Exists[models.Topic]())),
		rule.Field(&f.AIChapterIDs, rule.When(source == "ai" && f.TemplateID == 0, rule.Required, rule.Max(12), rule.Each(model.Exists[models.Chapter]()))),
		rule.Field(&f.AILanguage, rule.When(source == "ai" && f.TemplateID == 0, rule.Required, rule.In("bn", "en"))),
		rule.Field(&f.Difficulty, rule.Between(0, 5)),
		rule.Field(&f.Board, rule.When(f.Board != "", rule.In(models.Boards...))),
		rule.Field(&f.Year, rule.When(f.Year != 0, rule.Between(actions.FirstPaperYear, 2100))),
		rule.Field(&f.Count, rule.When(f.TemplateID == 0, rule.Required, rule.Between(5, most))),
		rule.Field(&f.Minutes, rule.When(f.Mode == "mock" && f.TemplateID == 0 && source != "ai", rule.Required, rule.Between(5, 180))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewAttempt]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Source == "" {
		form.Source = "system"
	}
	user := models.CurrentUser(r)

	// AI-generated questions: create the attempt and queue the AI writer.
	if form.Source == "ai" && form.TemplateID == 0 {
		minutes := 0
		if form.Mode == "mock" {
			minutes = min(max(form.Minutes, 0), 180)
		}
		attempt, err := aipractice.Start(r, user, form.AIChapterIDs, form.Count, form.Difficulty, form.AILanguage, minutes)
		if errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrAILimit) {
			return web.Invalid("ai_chapter_ids", err.Error())
		}
		if err != nil {
			return web.Fail(err)
		}
		return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
	}

	attempt, err := Start(r, user, form)
	if errors.Is(err, ErrNoTemplate) {
		return web.Invalid("template_id", "This ready-made mock test is not available for your group.")
	}
	if errors.Is(err, actions.ErrNoQuestions) {
		return web.Invalid("subject_ids", "There are no questions for this selection yet. Pick other chapters.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}

// ErrNoTemplate means the mock template is switched off or not for the student's group.
var ErrNoTemplate = errors.New("this ready-made mock test is not available")

// Templates are the active mock templates for the student's group, and those for every group.
func Templates(r *web.Request, user *models.User) ([]models.MockTemplate, error) {
	return model.Query[models.MockTemplate]().
		WhereEq("active", true).
		WhereGroup(func(q *model.Builder[models.MockTemplate]) *model.Builder[models.MockTemplate] {
			return q.WhereNull("track_id").OrWhereRelationEq("track", "slug", user.TrackSlug())
		}).
		OrderBy("sort").OrderBy("id").
		Get(r)
}

// Start turns the builder form into a practice set or mock test, with the student's group's negative marking.
func Start(r *web.Request, user *models.User, form NewAttempt) (*models.Attempt, error) {
	if form.TemplateID != 0 {
		return fromTemplate(r, user, form.TemplateID)
	}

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
		Title:      title(form, subjects, lang.BanglaPage(r)),
		BankOnly:   user.BankOnly(),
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

// fromTemplate starts a mock test from a template. Later edits to the template change only tests started after them.
func fromTemplate(r *web.Request, user *models.User, id int64) (*models.Attempt, error) {
	templates, err := Templates(r, user)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(templates, func(t models.MockTemplate) bool { return t.ID == id })
	if i < 0 {
		return nil, ErrNoTemplate
	}
	t := templates[i]
	name := t.NameEn
	if lang.BanglaPage(r) {
		name = t.NameBn
	}

	return actions.StartAttempt(r, user, actions.NewAttempt{
		Mode: models.Mock, Title: name, TrackID: t.TrackID, Minutes: t.DurationMinutes, NegativeMark: t.NegativeMark, Template: &t, BankOnly: user.BankOnly(),
	})
}

func Show(r *web.Request) *web.Response {
	attempt, err := model.FromRoute[models.Attempt](r, "attempt")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewAttempt(&attempt)); err != nil {
		return web.Fail(err)
	}

	// Opening a test can start its clock or hand it in, which is the student's to do.
	if !attempt.IsFinished() && actions.LooksOnly(r) {
		lang.Flash(r, "error", "This test is not finished. Only the student can open it.")
		return web.RedirectRoute("attempts.index")
	}

	if closed, err := actions.CloseStaleAISet(r, &attempt); err != nil {
		return web.Fail(err)
	} else if closed {
		return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
	}
	if attempt.UserID == models.CurrentUser(r).ID {
		if err := actions.OpenAISet(r, &attempt); err != nil {
			return web.Fail(err)
		}
	}
	if !attempt.IsFinished() && attempt.IsExpired(date.Now(r)) {
		if err := actions.Submit(r, &attempt); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.CheckDevice(&attempt, actions.DeviceID(r)); err != nil {
		return web.RedirectRoute("exams.show", "exam", *attempt.ExamID)
	}

	var writing *actions.SetProgress
	if attempt.IsPreparing() {
		if writing, err = actions.ProgressOf(r, &attempt); err != nil {
			return web.Fail(err)
		}
	}
	answers := []models.AttemptAnswer{}
	// A test shows no question before its clock starts.
	if writing == nil || attempt.RevealsAtOnce() {
		if answers, err = catalog.SheetAnswers(r, attempt.ID); err != nil {
			return web.Fail(err)
		}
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

	cards, fresh := []models.ConceptCard{}, []int64{}
	if attempt.Mode == models.Practice {
		var topics []int64
		for _, q := range sheet {
			if q.TopicID != nil && !slices.Contains(topics, *q.TopicID) {
				topics = append(topics, *q.TopicID)
			}
		}
		if cards, err = catalog.Cards(r, topics); err != nil {
			return web.Fail(err)
		}
		if fresh, err = catalog.FreshTopics(r, attempt.UserID, attempt.ID, topics); err != nil {
			return web.Fail(err)
		}
	}

	battle, err := actions.BattleOfAttempt(r, &attempt)
	if err != nil {
		return web.Fail(err)
	}

	groups := []actions.GroupName{}
	if attempt.IsFinished() && attempt.UserID == models.CurrentUser(r).ID {
		if groups, err = actions.GroupsToShareIn(r, attempt.UserID); err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.SubjectsIn(r, lang.BanglaPage(r), &attempt.Title); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Attempts/Show", inertia.Props{
		"groups":    groups,
		"battle":    battle,
		"cards":     cards,
		"fresh":     fresh,
		"exam":      exam,
		"writing":   writing,
		"problem":   actions.AIProblem(attempt.AIError),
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

func title(form NewAttempt, subjects []models.Subject, bangla bool) string {
	names := make([]string, 0, len(subjects))
	for _, s := range subjects {
		if bangla && s.NameBn != "" {
			names = append(names, s.NameBn)
			continue
		}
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
