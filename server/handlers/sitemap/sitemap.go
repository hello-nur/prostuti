// Package sitemap tells search engines which public pages exist: the 3D lab, the syllabus pages with published questions,
// and the exam routines and circulars, as each section's switch allows.
package sitemap

import (
	"encoding/xml"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
	"app/settings"
)

type url struct {
	Loc string `xml:"loc"`
}

type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	NS      string   `xml:"xmlns,attr"`
	URLs    []url    `xml:"url"`
}

type chapterPath struct {
	Level   string `db:"level"`
	Track   string `db:"track"`
	Subject string `db:"subject"`
	Number  int    `db:"number"`
}

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	base := strings.TrimRight(baseURL(r), "/")
	set := urlset{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: []url{{Loc: base + "/"}}}

	if cfg.Lab.OpenToVisitors() {
		set.URLs = append(set.URLs, url{Loc: base + "/try-lab"})
	}
	if cfg.Public.Learn.On {
		set.URLs = append(set.URLs, url{Loc: base + "/learn"})
		chapters, err := db.Select[chapterPath](r, `select distinct l.slug as level, t.slug as track, s.slug as subject, c.number
			from questions q join chapters c on c.id = q.chapter_id join subjects s on s.id = c.subject_id
			join subject_track st on st.subject_id = s.id join tracks t on t.id = st.track_id join levels l on l.id = t.level_id
			where t.active and q.status = ? and q.type = ? order by 1, 2, 3, 4`, models.Published, models.MCQ)
		if err != nil {
			return web.Fail(err)
		}
		seen := map[string]bool{}
		add := func(path string) {
			if !seen[path] {
				seen[path] = true
				set.URLs = append(set.URLs, url{Loc: base + path})
			}
		}
		for _, c := range chapters {
			add("/learn/" + c.Level)
			add("/learn/" + c.Level + "/" + c.Track)
			add("/learn/" + c.Level + "/" + c.Track + "/" + c.Subject)
			add(fmt.Sprintf("/learn/%s/%s/%s/%d", c.Level, c.Track, c.Subject, c.Number))
		}
	}
	if cfg.Public.Routines.On {
		tracks, err := db.Select[chapterPath](r, `select distinct l.slug as level, t.slug as track, '' as subject, 0 as number
			from exam_routines er join tracks t on t.id = er.track_id join levels l on l.id = t.level_id where t.active order by 1, 2`)
		if err != nil {
			return web.Fail(err)
		}
		for _, t := range tracks {
			set.URLs = append(set.URLs, url{Loc: base + "/learn/" + t.Level + "/" + t.Track + "/routine"})
		}
	}
	if cfg.Public.Circulars.On {
		set.URLs = append(set.URLs, url{Loc: base + "/circulars"})
		list, err := model.Query[models.Circular]().WhereEq("published", true).
			WhereGt("deadline", date.Now(r).AddDate(0, -6, 0)).OrderByDesc("deadline").Limit(2000).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, c := range list {
			set.URLs = append(set.URLs, url{Loc: base + c.Path()})
		}
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}

// Robots lets search engines read the public pages and keeps them out of the signed-in, admin and API areas.
func Robots(r *web.Request) *web.Response {
	base := strings.TrimRight(baseURL(r), "/")
	text := "User-agent: *\nDisallow: /admin\nDisallow: /api/\nDisallow: /tests\nDisallow: /dashboard\nAllow: /\n\nSitemap: " + base + "/sitemap.xml\n"

	return web.Text(text)
}

func baseURL(r *web.Request) string {
	return urls.To(r, "/")
}
