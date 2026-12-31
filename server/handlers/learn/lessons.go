package learn

import (
	"fmt"
	"html/template"

	"go.laravel.com/web"

	"app/booktext"
	"app/catalog"
	"app/lang"
	"app/links"
	"app/models"
	"app/seo"
	"app/settings"
)

// lessonPath is where a chapter's own text opens: whole for students, its first part for visitors. It is "" without one.
func lessonPath(r *web.Request, at place, free int) (string, error) {
	text, err := catalog.Reading(r, at.Chapter.ID, models.StudyVersion(r))
	switch {
	case err != nil || text == nil:
		return "", err
	case signedIn(r):
		return links.Path(r, fmt.Sprintf("/read/%d", at.Chapter.ID)), nil
	case free == 0:
		return "", nil
	}

	return fmt.Sprintf("%s/%s/%d/lesson", trackPath(at.Level, at.Track), at.Subject.Slug, at.Chapter.Number), nil
}

type lessonPart struct {
	Name string
	Text template.HTML
}

// Lesson is the first part of a chapter's own text, as many lessons as admins opened to everyone.
func Lesson(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	free := cfg.Search.FreeLessons
	if !cfg.Public.Learn.On || free == 0 {
		return web.Abort(404)
	}
	at, resp := chapterOf(r)
	if resp != nil {
		return resp
	}
	version := lang.Of(r)
	text, err := catalog.Reading(r, at.Chapter.ID, version)
	if err != nil {
		return web.Fail(err)
	}
	if text == nil {
		return web.Abort(404)
	}
	open, rest, total := []lessonPart{}, []string{}, 0
	for _, l := range booktext.Lessons(text.Body) {
		if l.Name != "" {
			total++
		}
		if total <= free {
			open = append(open, lessonPart{l.Name, l.HTML()})
		} else {
			rest = append(rest, l.Name)
		}
	}
	about, crumbs, err := aboutChapter(r, at)
	if err != nil {
		return web.Fail(err)
	}
	crumbs = append(crumbs, seo.Crumb{Name: about.Values["chapter"], Path: fmt.Sprintf("%s/%s/%d", trackPath(at.Level, at.Track), at.Subject.Slug, at.Chapter.Number)})
	about.Path += "/lesson"
	about.Crumbs = append(about.Crumbs, seo.Crumb{Name: nameOf(r, "Lessons", "পাঠ"), Path: about.Path})
	about.Values["lessons"] = seo.Count(total)
	whole := "/register"
	if signedIn(r) {
		whole = links.Path(r, fmt.Sprintf("/read/%d", at.Chapter.ID))
	}
	words := seo.Describe(r, "lesson", about)

	return show(r, "learn.lesson", words, struct {
		page
		place
		Intro   seo.Text
		Class   string
		Name    string
		Version string
		Open    []lessonPart
		// Rest are the names of the lessons that need an account, and Next is the number of the first.
		Rest  []string
		Next  int
		Whole string
	}{
		page: pageOf(r, crumbs...), place: at, Intro: words.Intro, Class: about.Values["class"], Name: about.Values["chapter"],
		Version: text.Version, Open: open, Rest: rest, Next: total - len(rest) + 1, Whole: whole,
	})
}
