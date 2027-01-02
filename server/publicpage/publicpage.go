// Package publicpage draws the public pages' words on the server. Most pages are drawn by React in the browser, but the
// robots of most search engines and AI assistants do not run it: they read only what the server sends.
package publicpage

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/lang"
	"app/look"
	"app/models"
	"app/resources"
	"app/seo"
	"app/settings"
)

// Page is what every page the server draws needs around its own words: the menu, the footer and the look.
type Page struct {
	// Stage draws the menu on the front page's picture instead of a green band.
	Stage    bool
	SignedIn bool
	// Language is the one the visitor reads in.
	Language string
	// Look is the theme, color and font, as on the student pages.
	Look look.Look
	// Site is what the footer shows, the same as SiteFooter in resources/js/components/SiteChrome.tsx.
	Site map[string]any
	// Brand is the site's name and logo, as in components/Logo.tsx.
	Brand look.Brand
}

func Of(r *web.Request) Page {
	cfg, err := settings.Get(r)
	if err != nil {
		r.Report(err)
		cfg = settings.Defaults()
	}

	return Page{
		SignedIn: models.CurrentUser(r) != nil, Language: lang.Of(r), Look: look.Of(r), Site: cfg.Site(),
		Brand: look.BrandOf(r, cfg.Website),
	}
}

// Say picks a text in the visitor's language.
func (p Page) Say(en, bn string) string {
	if p.Language == lang.Bangla && bn != "" {
		return bn
	}

	return en
}

// T is t() of resources/js/lib/lang.ts: a text of the student pages in the visitor's language, with {0}, {1}… filled in.
func (p Page) T(text string, values ...any) string {
	shown := text
	if p.Language == lang.Bangla {
		if bangla, ok := texts()[text]; ok {
			shown = p.Brand.Website.Bn(bangla)
		}
	} else {
		shown = p.Brand.Website.En(text)
	}
	for i, value := range values {
		shown = strings.ReplaceAll(shown, fmt.Sprintf("{%d}", i), fmt.Sprint(value))
	}

	return shown
}

var entry = regexp.MustCompile(`(?m)^ {4}(?:'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)"|(\w+)):\s+(?:'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)"),$`)

// texts are the texts of resources/js/lang/bn.ts, by the English one.
var texts = sync.OnceValue(func() map[string]string {
	plain := strings.NewReplacer(`\'`, `'`, `\"`, `"`, `\n`, "\n", `\\`, `\`)
	found := map[string]string{}
	for _, m := range entry.FindAllStringSubmatch(resources.Bangla, -1) {
		found[plain.Replace(m[1]+m[2]+m[3])] = plain.Replace(m[4] + m[5])
	}

	return found
})

// Known reports whether the student pages have this text in Bangla.
func Known(text string) bool {
	_, ok := texts()[text]

	return ok
}

// Words are what a page says until its React version is drawn.
type Words struct {
	Heading string
	// Lines are more lines of the heading, on the front page.
	Lines  []string
	Lead   string
	Blocks []Block
}

// Block is a part of a page: a heading with paragraphs, HTML that is already safe, a list, or any of them together.
type Block struct {
	Heading string
	Text    []string
	HTML    template.HTML
	Items   []Item
}

// Item is a line of a list. All of its parts may be empty but one.
type Item struct {
	Title string
	Text  string
	Href  string
}

// Picture is a picture that only some screens show.
type Picture struct {
	Src string
	// Media is the screens that show it, as a CSS media query.
	Media string
}

// stagePictures are the front page's picture for each kind of screen, of which a browser loads one. The same pictures are
// in resources/js/components/home/Stage.tsx.
func stagePictures(theme string) []Picture {
	const wide, tall, dark, light = "(min-width: 64rem)", "(max-width: 63.99rem)", "(prefers-color-scheme: dark)", "(prefers-color-scheme: light)"
	day := []Picture{{"/images/home/desk/wide-day.webp", wide}, {"/images/home/desk/tall-day.webp", tall}}
	night := []Picture{{"/images/home/desk/wide-night.webp", wide}, {"/images/home/desk/tall-night.webp", tall}}
	switch theme {
	case look.Light:
		return day
	case look.Dark:
		return night
	}

	var all []Picture
	for _, p := range day {
		all = append(all, Picture{p.Src, p.Media + " and " + light})
	}
	for _, p := range night {
		all = append(all, Picture{p.Src, p.Media + " and " + dark})
	}

	return all
}

// Describe gives a React page its search title, description and share picture, and puts its words into the HTML that is
// sent first. It gives back the words an admin wrote for the page.
func Describe(r *web.Request, key string, about seo.About, words func(p Page, own seo.Words) Words) seo.Words {
	own := seo.Describe(r, key, about)
	if key == "home" {
		// The largest thing on the screen, so the browser asks for it before the scripts.
		inertia.ViewData(r, "pictures", stagePictures(look.Theme(r)))
	}
	// Someone signed in, or coming from another page of the site, needs no words before the page itself.
	if r.Header.Get("X-Inertia") != "" || models.CurrentUser(r) != nil {
		return own
	}
	p := Of(r)
	p.Stage = key == "home"
	html, err := view.Render(r, "site.first", struct {
		Page
		Words Words
	}{p, words(p, own)})
	if err != nil {
		r.Report(err)
		return own
	}
	inertia.ViewData(r, "first", template.HTML(html))

	return own
}
