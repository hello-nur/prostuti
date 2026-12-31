// Package learn is the public syllabus anyone can read without signing in, rendered on the server so search engines see
// it: level, group, subject and chapter pages, each chapter with sample questions and a button to practise free.
package learn

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/publicpage"
	"app/seo"
	"app/settings"
)

type page struct {
	publicpage.Page
	Crumbs []seo.Crumb
}

// nameOf is a class, group or subject name in the visitor's language, for the lines that show only one.
func nameOf(r *web.Request, en, bn string) string {
	if lang.Of(r) == lang.Bangla {
		return cmp.Or(bn, en)
	}

	return en
}

func pageOf(r *web.Request, crumbs ...seo.Crumb) page {
	return page{Page: publicpage.Of(r), Crumbs: crumbs}
}

// show draws a page whole for visitors and search engines. Someone signed in gets the same content inside the layout of
// every other page, so their menu stays.
func show(r *web.Request, name string, words seo.Words, data any) *web.Response {
	if !signedIn(r) {
		return web.View(name, data)
	}
	html, err := view.Render(r, name, data)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Learn", inertia.Props{"title": words.Title, "html": string(html)})
}

// open reports whether the public syllabus is switched on.
func open(r *web.Request) bool {
	cfg, err := settings.Get(r)
	if err != nil {
		r.Report(err)
		return true
	}

	return cfg.Public.Learn.On
}

// groupName is a group's name where its class is not beside it: "SSC Science" and not "Science".
func groupName(level models.Level, track models.Track, language string) string {
	of, name, admission := level.NameEn, track.NameEn, " admission"
	if language == lang.Bangla {
		of, name, admission = level.NameBn, track.NameBn, " ভর্তি"
	}
	switch {
	case level.Slug == "admission":
		return name + admission
	case strings.HasPrefix(level.Slug, "ssc"), strings.HasPrefix(level.Slug, "hsc"), level.Slug == "diploma":
		if !strings.Contains(of, name) {
			return of + " " + name
		}
	}

	return name
}

// className is the class of a page: Class 6, or the exam for groups that are not a class of their own.
func className(level models.Level, track models.Track, language string) string {
	en, bn := level.NameEn, level.NameBn
	if level.Slug == "primary" || level.Slug == "junior" {
		en, bn = track.NameEn, track.NameBn
	}
	if language == lang.Bangla {
		return bn
	}

	return en
}

func learnCrumb(r *web.Request) seo.Crumb {
	return seo.Crumb{Name: nameOf(r, "Learn", "ফ্রি এমসিকিউ"), Path: "/learn"}
}

func levelCrumb(r *web.Request, level models.Level) seo.Crumb {
	return seo.Crumb{Name: nameOf(r, level.NameEn, level.NameBn), Path: "/learn/" + level.Slug}
}

func trackCrumb(r *web.Request, level models.Level, track models.Track) seo.Crumb {
	return seo.Crumb{Name: nameOf(r, track.NameEn, track.NameBn), Path: trackPath(level, track)}
}

func subjectCrumb(r *web.Request, level models.Level, track models.Track, subject models.Subject) seo.Crumb {
	return seo.Crumb{Name: nameOf(r, subject.NameEn, subject.NameBn), Path: trackPath(level, track) + "/" + subject.Slug}
}

func trackPath(level models.Level, track models.Track) string {
	return "/learn/" + level.Slug + "/" + track.Slug
}

// aboutSubject is what a subject's page and those of its chapters share: the main address and the names.
func aboutSubject(r *web.Request, level models.Level, track models.Track, subject models.Subject) (seo.About, error) {
	paths, err := seo.SubjectPaths(r)
	about := seo.About{Path: cmp.Or(paths[subject.ID], trackPath(level, track)+"/"+subject.Slug), Values: groupBlanks(r, level, track)}
	about.Values["subject"], about.Values["subject_en"] = nameOf(r, subject.NameEn, subject.NameBn), subject.NameEn

	return about, err
}

// groupBlanks are the blanks every page under a group can fill.
func groupBlanks(r *web.Request, level models.Level, track models.Track) seo.Blanks {
	language := lang.Of(r)

	return seo.Blanks{
		"class": className(level, track, language), "class_en": className(level, track, lang.English),
		"group": groupName(level, track, language), "group_en": groupName(level, track, lang.English),
	}
}

func signedIn(r *web.Request) bool {
	return models.CurrentUser(r) != nil
}

func Index(r *web.Request) *web.Response {
	if !open(r) {
		return web.Abort(404)
	}
	levels, err := model.Query[models.Level]().OrderBy("sort").
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.WhereEq("active", true).OrderBy("sort")
		}).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	papers, err := publicPapers(r, "")
	if err != nil {
		return web.Fail(err)
	}
	words := seo.Describe(r, "learn", seo.About{Path: "/learn"})

	return show(r, "learn.index", words, struct {
		page
		Intro  seo.Text
		Levels []models.Level
		Papers bool
	}{pageOf(r), words.Intro, levels, len(papers) > 0})
}

type trackPage struct {
	page
	Heading  string
	Intro    seo.Text
	Level    models.Level
	Track    models.Track
	Subjects []subjectRow
	Routine  bool
	Papers   []paperRow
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
	if !open(r) {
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
	language := lang.Of(r)
	class, classEn := level.NameEn, level.NameEn
	if language == lang.Bangla {
		class = level.NameBn
	}
	crumbs := []seo.Crumb{learnCrumb(r)}
	words := seo.Describe(r, "level", seo.About{
		Path: "/learn/" + level.Slug, Crumbs: append(crumbs, levelCrumb(r, level)), Values: seo.Blanks{"class": class, "class_en": classEn},
	})

	return show(r, "learn.level", words, struct {
		page
		Intro seo.Text
		Level models.Level
	}{pageOf(r, crumbs...), words.Intro, level})
}

func Track(r *web.Request) *web.Response {
	if !open(r) {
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
	papers, err := publicPapers(r, track.Slug)
	if err != nil {
		return web.Fail(err)
	}
	crumbs := []seo.Crumb{learnCrumb(r), levelCrumb(r, level)}
	about := seo.About{Path: trackPath(level, track), Crumbs: append(crumbs, trackCrumb(r, level, track)), Values: groupBlanks(r, level, track)}
	about.Values["subjects"] = seo.Count(len(subjects))
	words := seo.Describe(r, "track", about)

	return show(r, "learn.track", words, trackPage{
		page: pageOf(r, crumbs...), Heading: about.Values["group"], Intro: words.Intro,
		Level: level, Track: track, Subjects: subjects, Routine: cfg.Public.Routines.On, Sponsors: sponsors,
		Papers: papers[:min(len(papers), 10)],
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
	if !open(r) {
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
	total := 0
	for _, c := range chapters {
		total += c.Questions
	}
	crumbs := []seo.Crumb{learnCrumb(r), levelCrumb(r, level), trackCrumb(r, level, track)}
	about, err := aboutSubject(r, level, track, subject)
	if err != nil {
		return web.Fail(err)
	}
	about.Crumbs = append(crumbs, subjectCrumb(r, level, track, subject))
	about.Values["chapters"], about.Values["questions"] = seo.Count(len(chapters)), seo.Count(total)
	words := seo.Describe(r, "subject", about)

	return show(r, "learn.subject", words, struct {
		page
		Heading  string
		Class    string
		Intro    seo.Text
		Level    models.Level
		Track    models.Track
		Subject  models.Subject
		Chapters []chapterRow
	}{
		page: pageOf(r, crumbs...), Heading: about.Values["subject"], Class: about.Values["class"], Intro: words.Intro,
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

// place is where a chapter's page is in the syllabus.
type place struct {
	Level   models.Level
	Track   models.Track
	Subject models.Subject
	Chapter models.Chapter
}

func chapterOf(r *web.Request) (place, *web.Response) {
	level, track, ok, resp := trackOf(r)
	if !ok {
		return place{}, resp
	}
	subject, resp := subjectOf(r, track)
	if resp != nil {
		return place{}, resp
	}
	number, err := strconv.Atoi(r.PathValue("chapter"))
	if err != nil {
		return place{}, web.Abort(404)
	}
	chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).WhereEq("number", number).
		WithQuery("topics", func(q *model.Builder[models.Topic]) *model.Builder[models.Topic] { return q.OrderBy("id") }).First(r)
	if db.IsNotFound(err) {
		return place{}, web.Abort(404)
	}
	if err != nil {
		return place{}, web.Fail(err)
	}

	return place{level, track, subject, chapter}, nil
}

// aboutChapter is what the pages of a chapter share: the names, the main address and the pages above it.
func aboutChapter(r *web.Request, at place) (seo.About, []seo.Crumb, error) {
	crumbs := []seo.Crumb{learnCrumb(r), levelCrumb(r, at.Level), trackCrumb(r, at.Level, at.Track), subjectCrumb(r, at.Level, at.Track, at.Subject)}
	about, err := aboutSubject(r, at.Level, at.Track, at.Subject)
	if err != nil {
		return about, nil, err
	}
	name := cmp.Or(at.Chapter.In(models.EnglishVersion).Name, at.Chapter.Name)
	about.Values["chapter"], about.Values["chapter_en"] = nameOf(r, name, at.Chapter.In(models.BanglaVersion).Name), name
	about.Values["number"] = strconv.Itoa(at.Chapter.Number)
	about.Path += "/" + strconv.Itoa(at.Chapter.Number)
	about.Crumbs = append(slices.Clone(crumbs), seo.Crumb{Name: about.Values["chapter"], Path: about.Path})

	return about, crumbs, nil
}

func Chapter(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Public.Learn.On {
		return web.Abort(404)
	}
	at, resp := chapterOf(r)
	if resp != nil {
		return resp
	}
	level, track, subject, chapter := at.Level, at.Track, at.Subject, at.Chapter
	version := models.StudyVersion(r)
	questions, err := models.InVersion(actions.PublishedMCQs(), version).WhereEq("chapter_id", chapter.ID).With("translation").WithQuery("sources", models.ShownSources).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).OrderBy("id").Limit(cfg.Search.Samples).Get(r)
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
	about, crumbs, err := aboutChapter(r, at)
	if err != nil {
		return web.Fail(err)
	}
	about.Values["questions"], about.Values["shown"] = seo.Count(total), seo.Count(len(samples))
	about.Thin = total < cfg.Search.MinQuestions
	words := seo.Describe(r, "chapter", about)
	chapter.Name = chapter.BothNames(version)
	practise := "/register"
	lesson, err := lessonPath(r, at, cfg.Search.FreeLessons)
	if err != nil {
		return web.Fail(err)
	}
	if signedIn(r) {
		practise = "/subjects/" + subject.Slug
	}

	return show(r, "learn.chapter", words, struct {
		page
		Intro    seo.Text
		Class    string
		Level    models.Level
		Track    models.Track
		Subject  models.Subject
		Chapter  models.Chapter
		Samples  []sample
		Total    int
		Practise string
		// Lesson is where the chapter's own text opens, or "".
		Lesson string
	}{
		page: pageOf(r, crumbs...), Intro: words.Intro, Class: about.Values["class"],
		Level: level, Track: track, Subject: subject, Chapter: chapter, Samples: samples, Total: total, Practise: practise, Lesson: lesson,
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
	crumbs := []seo.Crumb{learnCrumb(r), levelCrumb(r, level), trackCrumb(r, level, track)}
	path := trackPath(level, track) + "/routine"
	about := seo.About{Path: path, Values: groupBlanks(r, level, track)}
	about.Crumbs = append(crumbs, seo.Crumb{Name: nameOf(r, "Exam routine", "পরীক্ষার রুটিন"), Path: path})
	words := seo.Describe(r, "routine", about)

	return show(r, "learn.routine", words, struct {
		page
		Heading string
		Intro   seo.Text
		Level   models.Level
		Track   models.Track
		Papers  []routineRow
		// Sources are where the dates were collected from, each once.
		Sources []routineSource
		Learn   bool
	}{
		page: pageOf(r, crumbs...), Heading: about.Values["group"], Intro: words.Intro,
		Level: level, Track: track, Papers: rows, Sources: sources, Learn: cfg.Public.Learn.On,
	})
}

type routineSource struct{ Name, Link string }

type routineRow struct {
	models.ExamRoutine
	When string
}
