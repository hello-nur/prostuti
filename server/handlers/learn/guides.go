package learn

import (
	"html/template"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/lang"
	"app/legal"
	"app/models"
	"app/seo"
)

func guidesCrumb(r *web.Request) seo.Crumb {
	return seo.Crumb{Name: nameOf(r, "Exam guides", "পরীক্ষার গাইড"), Path: "/guides"}
}

type guideRow struct {
	Path, Title, Summary string
}

type university struct {
	Name  string
	Units []models.AdmissionUnit
}

// Guides lists the exam guides and the units of the admission tests.
func Guides(r *web.Request) *web.Response {
	list, err := model.Query[models.Guide]().WhereEq("published", true).WhereNe("slug", models.AboutGuide).OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := model.Query[models.AdmissionUnit]().WhereEq("active", true).OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]guideRow, len(list))
	for i, g := range list {
		rows[i] = guideRow{Path: g.Path(), Title: guideText(r, g.TitleEn, g.TitleBn), Summary: guideText(r, g.DescriptionEn, g.DescriptionBn)}
	}
	universities := []university{}
	for _, u := range units {
		i := slices.IndexFunc(universities, func(x university) bool { return x.Name == u.University })
		if i < 0 {
			universities, i = append(universities, university{Name: u.University}), len(universities)
		}
		universities[i].Units = append(universities[i].Units, u)
	}
	words := seo.Describe(r, "guides", seo.About{Path: "/guides"})

	return show(r, "learn.guides", words, struct {
		page
		Intro        seo.Text
		Guides       []guideRow
		Universities []university
	}{pageOf(r), words.Intro, rows, universities})
}

// Guide shows a guide, and About the one about the site.
func Guide(r *web.Request) *web.Response {
	slug := r.PathValue("guide")
	if slug == models.AboutGuide {
		return web.Redirect("/about").WithStatus(301)
	}

	return showGuide(r, slug)
}

func About(r *web.Request) *web.Response {
	return showGuide(r, models.AboutGuide)
}

func showGuide(r *web.Request, slug string) *web.Response {
	guide, err := model.Query[models.Guide]().WhereEq("slug", slug).WhereEq("published", true).First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	title, body := guideText(r, guide.TitleEn, guide.TitleBn), nameOf(r, guide.BodyEn, guide.BodyBn)
	about := seo.About{Path: guide.Path(), Values: seo.Blanks{
		"guide": title, "guide_en": guideText(r, guide.TitleEn, ""), "summary": guideText(r, guide.DescriptionEn, guide.DescriptionBn),
	}}
	crumbs := []seo.Crumb{}
	if slug != models.AboutGuide {
		crumbs = append(crumbs, guidesCrumb(r))
		about.Crumbs = append(slices.Clone(crumbs), seo.Crumb{Name: title, Path: guide.Path()})
	}
	checked := ""
	if guide.CheckedOn != nil {
		checked = guide.CheckedOn.Format("2 January 2006")
	}
	p := pageOf(r, crumbs...)

	return show(r, "learn.guide", seo.Describe(r, "guide", about), struct {
		page
		Title    string
		Body     template.HTML
		Guide    models.Guide
		Checked  string
		Practice string
	}{p, title, legal.HTML(body, guideText(r, "{site}", "{site_bn}")), guide, checked, guide.Practice})
}

// guideText is a guide's words in the visitor's language with the site's name in them.
func guideText(r *web.Request, en, bn string) string {
	brand := pageOf(r).Brand

	return strings.NewReplacer("{site}", brand.NameEn, "{site_bn}", brand.NameBn).Replace(nameOf(r, en, bn))
}

type practiceSubject struct {
	Name, Path string
}

// Unit is the page of one unit of an admission test. Its facts are those admins keep in Admission.
func Unit(r *web.Request) *web.Response {
	unit, err := model.Query[models.AdmissionUnit]().WhereEq("slug", r.PathValue("unit")).WhereEq("active", true).First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := model.Query[models.Subject]().WhereIn("slug", unit.Subjects.V).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	paths := map[int64]string{}
	if open(r) {
		if paths, err = seo.SubjectPaths(r); err != nil {
			return web.Fail(err)
		}
	}
	practice := []practiceSubject{}
	for _, slug := range unit.Subjects.V {
		i := slices.IndexFunc(subjects, func(s models.Subject) bool { return s.Slug == slug })
		if i < 0 {
			continue
		}
		name := nameOf(r, subjects[i].NameEn, subjects[i].NameBn)
		if !slices.ContainsFunc(practice, func(p practiceSubject) bool { return p.Name == name }) {
			practice = append(practice, practiceSubject{Name: name, Path: paths[subjects[i].ID]})
		}
	}
	number := func(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }
	crumbs := []seo.Crumb{guidesCrumb(r)}
	path := "/guides/admission/" + unit.Slug
	words := seo.Describe(r, "unit", seo.About{
		Path: path, Crumbs: append(slices.Clone(crumbs), seo.Crumb{Name: unit.Title(), Path: path}),
		Values: seo.Blanks{"unit": unit.Title(), "university": unit.University, "questions": seo.Count(unit.Questions), "minutes": seo.Count(unit.Minutes)},
	})

	return show(r, "learn.unit", words, struct {
		page
		Unit     models.AdmissionUnit
		Negative string
		Subjects []practiceSubject
		Bangla   bool
	}{pageOf(r, crumbs...), unit, number(unit.NegativeMark), practice, lang.Of(r) == lang.Bangla})
}
