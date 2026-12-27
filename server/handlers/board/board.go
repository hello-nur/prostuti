// Package board is the Ask board: students ask about their subjects, the AI tutor answers and checks its answer, and
// teachers can answer too or correct it. What the AI cannot answer waits for a moderator. Students see approved
// questions and their own.
package board

import (
	"errors"
	"net/http"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/jobs"
	"app/lang"
	"app/models"
	"app/settings"
)

// Page is what the board shows a student: their track's subjects with chapters, the questions and how many asks
// are left today.
type Page struct {
	Subjects []SubjectOption     `json:"subjects"`
	Subject  *string             `json:"subject"`
	Items    []actions.BoardItem `json:"items"`
	Left     int                 `json:"left"`
	PerDay   int                 `json:"per_day"`
	// AI is whether the AI tutor answers new questions right now.
	AI bool `json:"ai"`
	// NeedsKey is whether it would, if the student had an AI key of their own.
	NeedsKey bool `json:"needs_key"`
}

type SubjectOption struct {
	ID       int64           `json:"id"`
	Slug     string          `json:"slug"`
	NameEn   string          `json:"name_en"`
	NameBn   string          `json:"name_bn"`
	Chapters []ChapterOption `json:"chapters"`
}

type ChapterOption struct {
	ID     int64  `json:"id"`
	Number int    `json:"number"`
	Name   string `json:"name"`
}

type filter struct {
	Subject string `json:"subject"`
}

// Load builds the board for the app: the newest questions.
func Load(r *web.Request) (Page, error) {
	page, items, err := load(r, pagination.Page{Number: 1, Size: 50})
	if err != nil {
		return Page{}, err
	}
	page.Items = items.Items()

	return page, nil
}

// load builds the board for the signed-in student without its questions, and one page of those.
func load(r *web.Request, at pagination.Page) (Page, *pagination.Paginator[actions.BoardItem], error) {
	user := models.CurrentUser(r)
	f, err := r.Query[filter]()
	if err != nil {
		return Page{}, nil, err
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return Page{}, nil, err
	}
	page := Page{Subjects: []SubjectOption{}, PerDay: cfg.Board.QuestionsPerDay, AI: actions.BoardAIOn(r, user.ID)}
	if cfg.Board.AIAnswers && !page.AI {
		state, err := actions.AIState(r, user.ID)
		if err != nil {
			return Page{}, nil, err
		}
		page.NeedsKey = state == actions.AINeedsKey
	}
	ids, err := subjectsOf(r, &page)
	if err != nil {
		return Page{}, nil, err
	}
	shown := ids
	for _, s := range page.Subjects {
		if s.Slug == f.Subject {
			shown = []int64{s.ID}
			page.Subject = &s.Slug
		}
	}
	items := pagination.New([]actions.BoardItem{}, 0, at)
	if len(shown) > 0 {
		if items, err = actions.BoardPage(r, actions.BoardFilter{SubjectIDs: shown, ForUser: user.ID}, at); err != nil {
			return Page{}, nil, err
		}
	}
	asked, err := actions.AskedToday(r, user.ID)
	if err != nil {
		return Page{}, nil, err
	}
	page.Left = max(0, cfg.Board.QuestionsPerDay-asked)

	return page, items, nil
}

// subjectsOf fills the student's track subjects and their chapters, and returns their ids.
func subjectsOf(r *web.Request, page *Page) ([]int64, error) {
	_, subjects, err := catalog.TrackSubjects(r, models.CurrentUser(r).TrackSlug())
	if err != nil {
		return []int64{}, nil // no track yet: an empty board
	}
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}
	chapters, err := model.Query[models.Chapter]().WhereIn("subject_id", ids).OrderBy("number").Get(r)
	if err != nil {
		return nil, err
	}
	chapters = models.ChaptersIn(models.StudyVersion(r), chapters)
	for _, s := range subjects {
		opt := SubjectOption{ID: s.ID, Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Chapters: []ChapterOption{}}
		for _, c := range chapters {
			if c.SubjectID == s.ID {
				opt.Chapters = append(opt.Chapters, ChapterOption{ID: c.ID, Number: c.Number, Name: c.Name})
			}
		}
		page.Subjects = append(page.Subjects, opt)
	}

	return ids, nil
}

// Subjects are the student's track subjects with their chapters.
func Subjects(r *web.Request) ([]SubjectOption, error) {
	page := Page{Subjects: []SubjectOption{}}
	_, err := subjectsOf(r, &page)

	return page.Subjects, err
}

// Allows reports whether a subject is one of the student's, and the chapter, if any, one of that subject's.
func Allows(r *web.Request, subjectID int64, chapterID *int64) (bool, error) {
	subjects, err := Subjects(r)
	if err != nil {
		return false, err
	}
	for _, s := range subjects {
		if s.ID == subjectID {
			return chapterID == nil || slices.ContainsFunc(s.Chapters, func(c ChapterOption) bool { return c.ID == *chapterID }), nil
		}
	}

	return false, nil
}

func Index(r *web.Request) *web.Response {
	page, items, err := load(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Board/Index", inertia.Props{"board": page, "items": items.WithQueryString()})
}

type AskForm struct {
	SubjectID int64  `json:"subject_id"`
	ChapterID *int64 `json:"chapter_id"`
	Body      string `json:"body"`
}

func (f *AskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SubjectID, rule.Required),
		rule.Field(&f.Body, rule.Required, rule.Min(15), rule.Max(1000)),
	)
}

// Ask saves the student's question and hands it to the AI tutor, or to the moderators when the tutor is off. The
// website and the app both use it.
func Ask(r *web.Request) (models.BoardQuestion, *web.Response) {
	form, err := r.Validate[AskForm]()
	if err != nil {
		return models.BoardQuestion{}, web.Fail(err)
	}

	return Send(r, form)
}

// Send is Ask for a question that is already checked, such as a post from a study group.
func Send(r *web.Request, form AskForm) (models.BoardQuestion, *web.Response) {
	var page Page
	ids, err := subjectsOf(r, &page)
	if err != nil {
		return models.BoardQuestion{}, web.Fail(err)
	}
	q, err := actions.AskBoard(r, models.CurrentUser(r), ids, actions.BoardAsk{SubjectID: form.SubjectID, ChapterID: form.ChapterID, Body: form.Body})
	for field, known := range map[string][]error{
		"body":       {actions.ErrBoardClosed, actions.ErrBoardLimit, actions.ErrBoardWords},
		"subject_id": {actions.ErrBoardSubject},
		"chapter_id": {actions.ErrBoardChapter},
	} {
		for _, e := range known {
			if errors.Is(err, e) {
				return models.BoardQuestion{}, web.Invalid(field, err.Error())
			}
		}
	}
	if err != nil {
		return models.BoardQuestion{}, web.Fail(err)
	}
	if actions.BoardAIOn(r, q.UserID) {
		if err := AskAI(r, q.ID, false); err != nil {
			return models.BoardQuestion{}, web.Fail(err)
		}
		waiting := models.BoardAIWaiting
		q.AIStatus = &waiting
	}

	return q, nil
}

// AskAI queues a question for the AI tutor, on the student's own AI or, for staff, the site's key.
func AskAI(r *web.Request, questionID int64, byStaff bool) error {
	if err := actions.HandToBoardAI(r, questionID); err != nil {
		return err
	}
	_, err := queue.Dispatch(r, jobs.AnswerBoardQuestion{QuestionID: questionID, ByStaff: byStaff})

	return err
}

func Store(r *web.Request) *web.Response {
	q, resp := Ask(r)
	if resp != nil {
		return resp
	}
	if q.AIStatus != nil {
		lang.Flash(r, "toast", "Sent. The AI tutor is writing your answer. · পাঠানো হয়েছে। এআই টিউটর উত্তর লিখছে।")
	} else {
		lang.Flash(r, "toast", "Sent. A moderator checks it, then a teacher answers. · পাঠানো হয়েছে। যাচাইয়ের পর শিক্ষক উত্তর দেবেন।")
	}

	return web.Back()
}

// Item finds one question the student may see: an approved one or their own.
func Item(r *web.Request) (actions.BoardItem, *web.Response) {
	q, err := model.Query[models.BoardQuestion]().FromRoute(r, "question")
	if err != nil {
		return actions.BoardItem{}, web.Fail(err)
	}
	user := models.CurrentUser(r)
	if q.Status != models.BoardApproved && q.UserID != user.ID {
		return actions.BoardItem{}, web.Abort(http.StatusNotFound)
	}
	items, err := actions.BoardItems(r, actions.BoardFilter{ID: q.ID, ForUser: user.ID})
	if err != nil {
		return actions.BoardItem{}, web.Fail(err)
	}
	if len(items) == 0 {
		return actions.BoardItem{}, web.Abort(http.StatusNotFound)
	}

	return items[0], nil
}

func Show(r *web.Request) *web.Response {
	item, resp := Item(r)
	if resp != nil {
		return resp
	}

	return inertia.Render("Board/Show", inertia.Props{"item": item})
}
