// Package learn is the public syllabus anyone can read without signing in, rendered on the server so search engines see
// it: level, group, subject and chapter pages, each chapter with sample questions and a button to practise free.
package learn

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/look"
	"app/models"
	"app/settings"
)

// Samples is how many published questions a chapter page shows.
const Samples = 10

const titles = "%s · Prostuti"

type crumb struct {
	Name string
	Href string
}

type page struct {
	Crumbs   []crumb
	SignedIn bool
	// Language is the one the visitor reads the menu in.
	Language string
	// Look is the theme, color and font, as on the student pages.
	Look look.Look
	// Site is what the footer shows, the same as SiteFooter in resources/js/components/SiteChrome.tsx.
	Site map[string]any
	// Brand is the site's name and logo, as in components/Logo.tsx.
	Brand look.Brand
}

// Say picks a menu text in the visitor's language.
func (p page) Say(en, bn string) string {
	if p.Language == lang.Bangla {
		return bn
	}

	return en
}

// nameOf is a class, group or subject name in the visitor's language, for the lines that show only one.
func nameOf(r *web.Request, en, bn string) string {
	if lang.Of(r) == lang.Bangla {
		return cmp.Or(bn, en)
	}

	return en
}

func pageOf(r *web.Request, crumbs ...crumb) page {
	cfg, err := settings.Get(r)
	if err != nil {
		r.Report(err)
		cfg = settings.Defaults()
	}

	return page{Crumbs: crumbs, SignedIn: signedIn(r), Language: lang.Of(r), Look: look.Of(r), Site: cfg.Site(), Brand: look.BrandOf(r, cfg.Website)}
}

// show draws a page whole for visitors and search engines. Someone signed in gets the same content inside the layout of
// every other page, so their menu stays.
func show(r *web.Request, name string, about head.Head, data any) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	about.TitleTemplate, about.Description = cfg.Website.En(about.TitleTemplate), cfg.Website.En(about.Description)
	head.Merge(r, about)
	if !signedIn(r) {
		return web.View(name, data)
	}
	html, err := view.Render(r, name, data)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Learn", inertia.Props{"title": about.Title, "html": string(html)})
}

// open reports whether the public syllabus is switched on, merging the section's own title when it is.
func open(r *web.Request) (settings.PublicSection, bool) {
	cfg, err := settings.Get(r)
	if err != nil {
		r.Report(err)
		return settings.DefaultPublic().Learn, true
	}

	return cfg.Public.Learn, cfg.Public.Learn.On
}

func signedIn(r *web.Request) bool {
	return models.CurrentUser(r) != nil
}

func Index(r *web.Request) *web.Response {
	section, on := open(r)
	if !on {
		return web.Abort(404)
	}
	levels, err := model.Query[models.Level]().OrderBy("sort").
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.WhereEq("active", true).OrderBy("sort")
		}).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	about := head.Head{Title: section.Title, TitleTemplate: titles, Description: section.Description}

	return show(r, "learn.index", about, struct {
		page
		Levels []models.Level
	}{pageOf(r), levels})
}

type trackPage struct {
	page
	Level    models.Level
	Track    models.Track
	Subjects []subjectRow
	Routine  bool
	// Sponsors are credited at the foot of the page, never on Class 1–5 pages.
	Sponsors []models.Sponsor
}

type subjectRow struct {
	models.Subject
	Chapters  int
	Questions int
}

func trackOf(r *web.Request) (models.Level, models.Track, bool, *web.Response) {
	level, err := model.Query[models.Level]().WhereEq("slug", r.PathValue("level")).First(r)
	if db.IsNotFound(err) {
		return level, models.Track{}, false, web.Abort(404)
	}
	if err != nil {
		return level, models.Track{}, false, web.Fail(err)
	}
	track, err := model.Query[models.Track]().WhereEq("level_id", level.ID).WhereEq("slug", r.PathValue("track")).WhereEq("active", true).First(r)
	if db.IsNotFound(err) {
		return level, track, false, web.Abort(404)
	}
	if err != nil {
		return level, track, false, web.Fail(err)
	}

	return level, track, true, nil
}

func Level(r *web.Request) *web.Response {
	if _, on := open(r); !on {
		return web.Abort(404)
	}
	level, err := model.Query[models.Level]().WhereEq("slug", r.PathValue("level")).
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.WhereEq("active", true).OrderBy("sort")
		}).First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	about := head.Head{
		Title: level.NameEn + " MCQ practice", TitleTemplate: titles,
		Description: fmt.Sprintf("Free %s MCQs by group, subject and chapter. %s প্রস্তুতি।", level.NameEn, level.NameBn),
	}

	return show(r, "learn.level", about, struct {
		page
		Level models.Level
	}{pageOf(r, crumb{nameOf(r, "Learn", "ফ্রি এমসিকিউ"), "/learn"}), level})
}

func Track(r *web.Request) *web.Response {
	if _, on := open(r); !on {
		return web.Abort(404)
	}
	level, track, ok, resp := trackOf(r)
	if !ok {
		return resp
	}
	subjects, err := db.Select[subjectRow](r, `select s.*, cast(count(distinct c.id) as integer) as chapters,
			cast(count(q.id) as integer) as questions
		from subject_track st join subjects s on s.id = st.subject_id
		left join chapters c on c.subject_id = s.id
		left join questions q on q.chapter_id = c.id and q.status = ? and q.type = ? and `+models.VersionSQL("q")+`
		where st.track_id = ? group by s.id, st.sort order by st.sort`, models.Published, models.MCQ, models.StudyVersion(r), track.ID)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	sponsors, err := actions.SponsorsFor(r, level.Slug, track.Slug)
	if err != nil {
		return web.Fail(err)
	}
	about := head.Head{
		Title: track.NameEn + " MCQ by subject", TitleTemplate: titles,
		Description: fmt.Sprintf("%s: chapter-wise MCQs for every subject. %s।", track.NameEn, track.NameBn),
	}

	return show(r, "learn.track", about, trackPage{
		page:  pageOf(r, crumb{nameOf(r, "Learn", "ফ্রি এমসিকিউ"), "/learn"}, crumb{nameOf(r, level.NameEn, level.NameBn), "/learn/" + level.Slug}),
		Level: level, Track: track, Subjects: subjects, Routine: cfg.Public.Routines.On, Sponsors: sponsors,
	})
}

type chapterRow struct {
	models.Chapter
	Questions int
}

func subjectOf(r *web.Request, track models.Track) (models.Subject, *web.Response) {
	subject, err := model.Query[models.Subject]().WhereEq("slug", r.PathValue("subject")).
		WhereIn("id", db.Table("subject_track").WhereEq("track_id", track.ID).Select("subject_id")).First(r)
	if db.IsNotFound(err) {
		return subject, web.Abort(404)
	}
	if err != nil {
		return subject, web.Fail(err)
	}

	return subject, nil
}

func Subject(r *web.Request) *web.Response {
	if _, on := open(r); !on {
		return web.Abort(404)
	}
	level, track, ok, resp := trackOf(r)
	if !ok {
		return resp
	}
	subject, resp := subjectOf(r, track)
	if resp != nil {
		return resp
	}
	version := models.StudyVersion(r)
	chapters, err := db.Select[chapterRow](r, `select c.*, cast(count(q.id) as integer) as questions from chapters c
		left join questions q on q.chapter_id = c.id and q.status = ? and q.type = ? and `+models.VersionSQL("q")+`
		where c.subject_id = ? group by c.id order by c.number`, models.Published, models.MCQ, version, subject.ID)
	if err != nil {
		return web.Fail(err)
	}
	for i := range chapters {
		chapters[i].Name = chapters[i].BothNames(version)
	}
	about := head.Head{
		Title: fmt.Sprintf("%s MCQ · %s", subject.NameEn, track.NameEn), TitleTemplate: titles,
		Description: fmt.Sprintf("%s (%s) syllabus for %s with free chapter-wise MCQs and answers.", subject.NameEn, subject.NameBn, track.NameEn),
	}

	return show(r, "learn.subject", about, struct {
		page
		Level    models.Level
		Track    models.Track
		Subject  models.Subject
		Chapters []chapterRow
	}{
		page:  pageOf(r, crumb{nameOf(r, "Learn", "ফ্রি এমসিকিউ"), "/learn"}, crumb{nameOf(r, level.NameEn, level.NameBn), "/learn/" + level.Slug}, crumb{nameOf(r, track.NameEn, track.NameBn), "/learn/" + level.Slug + "/" + track.Slug}),
		Level: level, Track: track, Subject: subject, Chapters: chapters,
	})
}

type sample struct {
	Number      int
	Stem        string
	Options     []sampleOption
	Explanation *string
	Exams       []string
}

type sampleOption struct {
	Letter  string
	Text    string
	Correct bool
}

func Chapter(r *web.Request) *web.Response {
	if _, on := open(r); !on {
		return web.Abort(404)
	}
	level, track, ok, resp := trackOf(r)
	if !ok {
		return resp
	}
	subject, resp := subjectOf(r, track)
	if resp != nil {
		return resp
	}
	number, err := strconv.Atoi(r.PathValue("chapter"))
	if err != nil {
		return web.Abort(404)
	}
	chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).WhereEq("number", number).
		WithQuery("topics", func(q *model.Builder[models.Topic]) *model.Builder[models.Topic] { return q.OrderBy("id") }).First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	version := models.StudyVersion(r)
	chapter.Name = chapter.BothNames(version)
	questions, err := models.InVersion(actions.PublishedMCQs(), version).WhereEq("chapter_id", chapter.ID).With("translation").WithQuery("sources", models.ShownSources).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).OrderBy("id").Limit(Samples).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	total, err := models.InVersion(actions.PublishedMCQs(), version).WhereEq("chapter_id", chapter.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	samples := make([]sample, 0, len(questions))
	for i, q := range questions {
		q = q.In(version)
		s := sample{Number: i + 1, Stem: q.Stem, Explanation: q.Explanation}
		for _, e := range q.PastExams() {
			s.Exams = append(s.Exams, e.Badge())
		}
		for i, o := range q.Options {
			s.Options = append(s.Options, sampleOption{Letter: string(rune('A' + i)), Text: o.Text, Correct: o.IsCorrect})
		}
		samples = append(samples, s)
	}
	about := head.Head{
		Title: fmt.Sprintf("%s MCQ · %s %s", chapter.Name, subject.NameEn, track.NameEn), TitleTemplate: titles,
		Description: fmt.Sprintf("%d MCQs on %s (%s, chapter %d) with answers. Practise free on Prostuti.", total, chapter.Name, subject.NameEn, chapter.Number),
	}
	practise := "/register"
	if signedIn(r) {
		practise = "/subjects/" + subject.Slug
	}
	base := "/learn/" + level.Slug + "/" + track.Slug

	return show(r, "learn.chapter", about, struct {
		page
		Level    models.Level
		Track    models.Track
		Subject  models.Subject
		Chapter  models.Chapter
		Samples  []sample
		Total    int
		Practise string
	}{
		page: pageOf(r,
			crumb{nameOf(r, "Learn", "ফ্রি এমসিকিউ"), "/learn"}, crumb{nameOf(r, level.NameEn, level.NameBn), "/learn/" + level.Slug}, crumb{nameOf(r, track.NameEn, track.NameBn), base}, crumb{nameOf(r, subject.NameEn, subject.NameBn), base + "/" + subject.Slug},
		),
		Level: level, Track: track, Subject: subject, Chapter: chapter, Samples: samples, Total: total, Practise: practise,
	})
}

// Routine is a group's public exam routine: the papers still to come.
func Routine(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Public.Routines.On {
		return web.Abort(404)
	}
	level, track, ok, resp := trackOf(r)
	if !ok {
		return resp
	}
	papers, err := actions.Routine(r, track.Slug)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]routineRow, len(papers))
	sources := []routineSource{}
	for i, p := range papers {
		rows[i] = routineRow{ExamRoutine: p, When: p.StartsAt.In(actions.Dhaka).Format("Mon 2 Jan 2006, 3:04 PM")}
		if p.SourceName != nil {
			from := routineSource{Name: *p.SourceName}
			if p.SourceLink != nil {
				from.Link = *p.SourceLink
			}
			if !slices.Contains(sources, from) {
				sources = append(sources, from)
			}
		}
	}
	about := head.Head{
		Title: fmt.Sprintf("%s exam routine · %s", track.NameEn, cfg.Public.Routines.Title), TitleTemplate: titles,
		Description: fmt.Sprintf("%s exam routine (%s): every paper with its date and time. %s", track.NameEn, track.NameBn, cfg.Public.Routines.Description),
	}
	base := "/learn/" + level.Slug + "/" + track.Slug

	return show(r, "learn.routine", about, struct {
		page
		Level  models.Level
		Track  models.Track
		Papers []routineRow
		// Sources are where the dates were collected from, each once.
		Sources []routineSource
		Learn   bool
	}{
		page:  pageOf(r, crumb{nameOf(r, "Learn", "ফ্রি এমসিকিউ"), "/learn"}, crumb{nameOf(r, level.NameEn, level.NameBn), "/learn/" + level.Slug}, crumb{nameOf(r, track.NameEn, track.NameBn), base}),
		Level: level, Track: track, Papers: rows, Sources: sources, Learn: cfg.Public.Learn.On,
	})
}

type routineSource struct{ Name, Link string }

type routineRow struct {
	models.ExamRoutine
	When string
}
