// Package sitemap tells search engines which public pages exist: the 3D lab, the syllabus pages with published questions,
// and the exam routines and circulars, as each section's switch allows.
package sitemap

import (
	"encoding/xml"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/actions"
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

func Show(r *web.Request) *web.Response {
	pages, err := seo.PublicPages(r)
	if err != nil {
		return web.Fail(err)
	}
	base := strings.TrimRight(seo.Address(r, "/"), "/")
	set := urlset{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: make([]url, len(pages))}
	for i, page := range pages {
		set.URLs[i].Loc = base + page.Path
		if !page.Changed.IsZero() {
			set.URLs[i].Changed = page.Changed.In(actions.Dhaka).Format(time.DateOnly)
		}
	}
	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}

// Robots tells search engines and AI assistants what they may read.
func Robots(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(seo.RobotsTxt(cfg.Search.Blocked, seo.Address(r, "/sitemap.xml")))
}

// Key shows Bing that whoever tells it about new pages owns the site.
func Key(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if cfg.Search.IndexNowKey == "" {
		return web.Abort(404)
	}

	return web.Text(cfg.Search.IndexNowKey)
}
