// Package sitemap tells search engines which public pages exist: the 3D lab, the syllabus pages with published questions,
// and the exam routines and circulars, as each section's switch allows.
package sitemap

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/seo"
	"app/settings"
)

type url struct {
	Loc string `xml:"loc"`
	// Changed is the day the page's content last changed, where it is known.
	Changed string `xml:"lastmod,omitempty"`
}

type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	NS      string   `xml:"xmlns,attr"`
	URLs    []url    `xml:"url"`
}

type routinePath struct {
	Level string `db:"level"`
	Track string `db:"track"`
}

// chapter is a chapter with published questions.
type chapter struct {
	SubjectID int64     `db:"subject_id" json:"subject_id"`
	Number    int       `db:"number" json:"number"`
	Changed   time.Time `db:"changed" json:"changed"`
}

// chapters reads every question, so its answer is kept for an hour.
func chapters(ctx context.Context) ([]chapter, error) {
	return cache.Remember(ctx, "sitemap:chapters", time.Hour, func(ctx context.Context) ([]chapter, error) {
		return db.Select[chapter](ctx, `select c.subject_id, c.number, max(q.updated_at) as changed
			from questions q join chapters c on c.id = q.chapter_id
			where q.status = ? and q.type = ? group by c.id order by c.subject_id, c.number`, models.Published, models.MCQ)
	})
}

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	base := strings.TrimRight(seo.Address(r, "/"), "/")
	set := urlset{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	add := func(path string, changed time.Time) {
		page := url{Loc: base + path}
		if !changed.IsZero() {
			page.Changed = changed.In(actions.Dhaka).Format(time.DateOnly)
		}
		set.URLs = append(set.URLs, page)
	}
	never := time.Time{}

	add("/", never)
	if cfg.Lab.OpenToVisitors() {
		add("/try-lab", never)
	}
	for _, path := range []string{"/for-parents", "/for-teachers", "/help"} {
		add(path, never)
	}
	if cfg.ContactForm {
		add("/contact", never)
	}
	add("/privacy", never)
	add("/terms", never)
	if cfg.Public.Learn.On {
		if err := addLearn(r, add); err != nil {
			return web.Fail(err)
		}
	}
	if cfg.Public.Routines.On {
		tracks, err := db.Select[routinePath](r, `select distinct l.slug as level, t.slug as track
			from exam_routines er join tracks t on t.id = er.track_id join levels l on l.id = t.level_id where t.active order by 1, 2`)
		if err != nil {
			return web.Fail(err)
		}
		for _, t := range tracks {
			add("/learn/"+t.Level+"/"+t.Track+"/routine", never)
		}
	}
	if cfg.Public.Circulars.On {
		add("/circulars", never)
		list, err := model.Query[models.Circular]().WhereEq("published", true).
			WhereGt("deadline", date.Now(r).AddDate(0, -6, 0)).OrderByDesc("deadline").Limit(2000).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, c := range list {
			add(c.Path(), c.UpdatedAt)
		}
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}

// addLearn adds the syllabus: every subject once, under its main address, with the chapters that have questions. The
// pages above a subject are there when it is.
func addLearn(r *web.Request, add func(string, time.Time)) error {
	list, err := chapters(r)
	if err != nil {
		return err
	}
	paths, err := seo.SubjectPaths(r)
	if err != nil {
		return err
	}
	groups, err := db.Select[struct {
		SubjectID int64  `db:"subject_id"`
		Level     string `db:"level"`
		Track     string `db:"track"`
	}](r, `select st.subject_id, l.slug as level, t.slug as track from subject_track st join tracks t on t.id = st.track_id
		join levels l on l.id = t.level_id where t.active order by l.sort, l.id, t.sort, t.id`)
	if err != nil {
		return err
	}

	add("/learn", time.Time{})
	filled, latest := map[int64]bool{}, map[int64]time.Time{}
	for _, c := range list {
		filled[c.SubjectID] = true
		if c.Changed.After(latest[c.SubjectID]) {
			latest[c.SubjectID] = c.Changed
		}
	}
	seen := map[string]bool{}
	for _, g := range groups {
		for _, path := range []string{"/learn/" + g.Level, "/learn/" + g.Level + "/" + g.Track} {
			if filled[g.SubjectID] && !seen[path] {
				seen[path] = true
				add(path, time.Time{})
			}
		}
	}
	var subject int64
	for _, c := range list {
		path := paths[c.SubjectID]
		if path == "" {
			continue // No active group studies it.
		}
		if c.SubjectID != subject {
			subject = c.SubjectID
			add(path, latest[subject])
		}
		add(fmt.Sprintf("%s/%d", path, c.Number), c.Changed)
	}

	return nil
}

// Robots lets search engines read the public pages and keeps them out of the signed-in, admin and API areas.
func Robots(r *web.Request) *web.Response {
	base := strings.TrimRight(seo.Address(r, "/"), "/")
	text := "User-agent: *\nDisallow: /admin\nDisallow: /api/\nDisallow: /tests\nDisallow: /dashboard\nAllow: /\n\nSitemap: " + base + "/sitemap.xml\n"

	return web.Text(text)
}
