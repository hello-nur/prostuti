// Package api serves the Android app: the syllabus, published questions and question reports.
package api

import (
	"slices"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

type catalogLevel struct {
	Slug   string         `json:"slug"`
	NameEn string         `json:"name_en"`
	NameBn string         `json:"name_bn"`
	Tracks []catalogTrack `json:"tracks"`
}

type catalogTrack struct {
	Slug         string   `json:"slug"`
	NameEn       string   `json:"name_en"`
	NameBn       string   `json:"name_bn"`
	NegativeMark float64  `json:"negative_mark"`
	Subjects     []string `json:"subjects"`
	// Open is false for groups without published questions yet, such as new school classes: show them as coming soon.
	Open bool `json:"open"`
}

type catalogSubject struct {
	Slug     string           `json:"slug"`
	NameEn   string           `json:"name_en"`
	NameBn   string           `json:"name_bn"`
	Icon     *string          `json:"icon"`
	Chapters []catalogChapter `json:"chapters"`
}

type catalogChapter struct {
	Number    int    `json:"number"`
	Name      string `json:"name"`
	Questions int    `json:"questions"`
}

// Catalog returns every level, group and subject with its chapters and published question counts.
func Catalog(r *web.Request) *web.Response {
	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.WhereEq("active", true).OrderBy("sort").WithQuery("subjects", func(q *model.Builder[models.Subject]) *model.Builder[models.Subject] {
				return q.OrderBy("subject_track.sort")
			})
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	subjects, err := model.Query[models.Subject]().
		WithQuery("chapters", func(q *model.Builder[models.Chapter]) *model.Builder[models.Chapter] {
			return q.OrderByRaw(models.AppNumberSQL).WithCountQuery("questions", func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
				return q.WhereEq("status", models.Published)
			})
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	open, err := catalog.OpenTracks(r)
	if err != nil {
		return web.Fail(err)
	}

	templates, err := catalogTemplates(r, subjects)
	if err != nil {
		return web.Fail(err)
	}

	out := struct {
		Levels   []catalogLevel   `json:"levels"`
		Subjects []catalogSubject `json:"subjects"`
		// MockTemplates are ready-made mock tests the app shows as presets; it keeps its own as an offline fallback.
		MockTemplates []catalogTemplate `json:"mock_templates"`
	}{MockTemplates: templates}
	for _, l := range levels {
		level := catalogLevel{Slug: l.Slug, NameEn: l.NameEn, NameBn: l.NameBn}
		for _, t := range l.Tracks {
			track := catalogTrack{Slug: t.Slug, NameEn: t.NameEn, NameBn: t.NameBn, NegativeMark: t.NegativeMark, Open: slices.Contains(open, t.Slug)}
			for _, s := range t.Subjects {
				track.Subjects = append(track.Subjects, s.Slug)
			}
			level.Tracks = append(level.Tracks, track)
		}
		// A level whose groups are all still hidden stays out, as older apps expect every level to have groups.
		if len(level.Tracks) > 0 {
			out.Levels = append(out.Levels, level)
		}
	}
	for _, s := range subjects {
		subject := catalogSubject{Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Icon: s.Icon}
		for _, c := range s.Chapters {
			subject.Chapters = append(subject.Chapters, catalogChapter{Number: c.ForApp(), Name: c.Name, Questions: deref(c.QuestionsCount)})
		}
		out.Subjects = append(out.Subjects, subject)
	}

	return web.JSON(out).WithHeader("Cache-Control", "public, max-age=300")
}

type catalogTemplatePart struct {
	Subject string `json:"subject"`
	Count   int    `json:"count"`
}

type catalogTemplate struct {
	ID              int64                 `json:"id"`
	Track           *string               `json:"track"`
	NameEn          string                `json:"name_en"`
	NameBn          string                `json:"name_bn"`
	DurationMinutes int                   `json:"duration_minutes"`
	NegativeMark    float64               `json:"negative_mark"`
	Total           int                   `json:"total"`
	Parts           []catalogTemplatePart `json:"parts"`
}

// catalogTemplates lists the active mock templates with group and subject slugs, which is how the app names them.
func catalogTemplates(r *web.Request, subjects []models.Subject) ([]catalogTemplate, error) {
	list, err := model.Query[models.MockTemplate]().With("track").WhereEq("active", true).OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	slugs := make(map[int64]string, len(subjects))
	for _, s := range subjects {
		slugs[s.ID] = s.Slug
	}

	out := make([]catalogTemplate, 0, len(list))
	for _, t := range list {
		if t.Track != nil && !t.Track.Active {
			continue
		}
		// The app picks from whole subjects, so it would fill a 1st paper with 2nd paper questions.
		if slices.ContainsFunc(t.Distribution.V, func(p models.TemplatePart) bool { return len(p.ChapterIDs) > 0 }) {
			continue
		}
		item := catalogTemplate{
			ID: t.ID, NameEn: t.NameEn, NameBn: t.NameBn, DurationMinutes: t.DurationMinutes,
			NegativeMark: t.NegativeMark, Total: t.Total(), Parts: []catalogTemplatePart{},
		}
		if t.Track != nil {
			item.Track = &t.Track.Slug
		}
		for _, p := range t.Distribution.V {
			item.Parts = append(item.Parts, catalogTemplatePart{Subject: slugs[p.SubjectID], Count: p.Count})
		}
		out = append(out, item)
	}

	return out, nil
}

type QuestionQuery struct {
	Subject string  `json:"subject"`
	Chapter int     `json:"chapter"`
	Count   int     `json:"count"`
	Exclude []int64 `json:"exclude"`
	// Types lists the question types the app can show, comma separated; older apps send none and get MCQs only.
	Types string `json:"types"`
}

func (f *QuestionQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(40)),
		rule.Field(&f.Count, rule.Between(0, 50)),
		rule.Field(&f.Exclude, rule.Max(500)),
	)
}

type apiQuestion struct {
	ID          int64    `json:"id"`
	Subject     string   `json:"subject"`
	Chapter     int      `json:"chapter"`
	Question    string   `json:"q"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	Explanation *string  `json:"explanation"`
	Difficulty  int      `json:"difficulty"`
	CheckedBy   string   `json:"checked_by,omitempty"`
	TopicID     *int64   `json:"topic_id,omitempty"`
	// Sources are the real exams the question came in.
	Sources []models.PastExam `json:"sources,omitempty"`

	// Type and the fields after it are sent only for types other than MCQ, to apps that asked for them.
	Type      models.QuestionType `json:"type,omitempty"`
	OptionIDs []int64             `json:"option_ids,omitempty"`
	Images    []*string           `json:"images,omitempty"`
	Audio     *string             `json:"audio,omitempty"`
	Pairs     []string            `json:"pairs,omitempty"`
}

// askedTypes are the question types an app said it can show, MCQ always among them.
func askedTypes(list string) []models.QuestionType {
	out := []models.QuestionType{models.MCQ}
	for _, t := range strings.Split(list, ",") {
		t := models.QuestionType(strings.TrimSpace(t))
		if t != models.MCQ && slices.Contains(models.AutoTypes, t) && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}

	return out
}

// toAPI is a question as the app stores it: options in order, the right one's index, and for other types the extra
// parts with absolute media links, so the app can show them offline once fetched. Its text is in the student's version.
func toAPI(r *web.Request, link func(*string) *string, q models.Question, subject string) apiQuestion {
	q = q.In(models.StudyVersion(r))
	answer := -1
	options := make([]string, len(q.Options))
	for i, o := range q.Options {
		options[i] = o.Text
		if o.IsCorrect && answer < 0 && q.Type.IsChoice() {
			answer = i
		}
	}
	chapter := 0
	if q.Chapter != nil {
		chapter = q.Chapter.ForApp()
	}
	out := apiQuestion{
		ID: q.ID, Subject: subject, Chapter: chapter, Question: q.Stem,
		Options: options, Answer: answer, Explanation: q.Explanation, Difficulty: q.Difficulty, TopicID: q.TopicID,
		Sources: q.PastExams(),
	}
	if q.Type == models.MCQ || q.Type == "" {
		return out
	}
	out.Type = q.Type
	abs := func(p *string) *string {
		if u := link(p); u != nil {
			full := absoluteURL(r, *u)
			return &full
		}
		return nil
	}
	out.Audio = abs(q.AudioPath)
	for _, o := range q.Options {
		out.OptionIDs = append(out.OptionIDs, o.ID)
		if q.Type == models.Picture {
			out.Images = append(out.Images, abs(o.ImagePath))
		}
		if q.Type == models.Match && o.MatchText != nil {
			out.Pairs = append(out.Pairs, *o.MatchText)
		}
	}

	return out
}

func absoluteURL(r *web.Request, link string) string {
	if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
		return link
	}

	return strings.TrimRight(urls.To(r, "/"), "/") + "/" + strings.TrimLeft(link, "/")
}

// Questions returns random published questions of a subject (and optionally one chapter), with answers for offline use.
func Questions(r *web.Request) *web.Response {
	query, err := r.Query[QuestionQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if query.Count == 0 {
		query.Count = 20
	}

	subject, err := model.Query[models.Subject]().WhereEq("slug", query.Subject).First(r)
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.Question]().
		WhereEq("subject_id", subject.ID).
		WhereEq("status", models.Published).
		WhereIn("type", askedTypes(query.Types)).
		With("chapter", "translation").
		WithQuery("sources", models.ShownSources).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		})
	if query.Chapter > 0 {
		chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).WhereRaw(models.AppNumberSQL+" = ?", query.Chapter).First(r)
		if err != nil {
			return web.Fail(err)
		}
		q = q.WhereEq("chapter_id", chapter.ID)
	}
	if len(query.Exclude) > 0 {
		q = q.WhereNotIn("id", query.Exclude)
	}

	questions, err := q.InRandomOrder().Limit(query.Count).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	link := catalog.MediaLinker(r)
	out := make([]apiQuestion, 0, len(questions))
	for _, item := range questions {
		out = append(out, toAPI(r, link, item, subject.Slug))
	}

	return web.JSON(map[string]any{"questions": out})
}

type NewReport struct {
	QuestionID int64   `json:"question_id"`
	Reason     string  `json:"reason"`
	Note       *string `json:"note"`
}

func (f *NewReport) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QuestionID, rule.Required, model.Exists[models.Question]()),
		rule.Field(&f.Reason, rule.Required, rule.In(models.ReportReasons...)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

// Report lets the app flag a server question, naming the student when the app is signed in.
func Report(r *web.Request) *web.Response {
	form, err := r.Validate[NewReport]()
	if err != nil {
		return web.Fail(err)
	}

	var reporter *int64
	if user, err := User(r); err == nil && user != nil {
		reporter = &user.ID
	}

	if err := actions.ReportQuestion(r, form.QuestionID, reporter, form.Reason, form.Note); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"ok": true}).WithStatus(201)
}

func deref(n *int) int {
	if n == nil {
		return 0
	}

	return *n
}
