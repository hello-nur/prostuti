package seo

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/catalog"
	"app/lang"
	"app/models"
	"app/settings"
)

// The share picture that comes with the site, in the size every app shows whole.
const (
	SharePicture = "/images/share.png"
	ShareWidth   = 1200
	ShareHeight  = 630
)

// About is one page as search engines and shared links should know it.
type About struct {
	Values Blanks
	// Path is the page's main address, for a page that opens at more than one.
	Path string
	// Thin marks a page with too little on it to send search engines to.
	Thin bool
	// Crumbs are the pages above it.
	Crumbs []Crumb
}

type Crumb struct{ Name, Path string }

// Words are a page's texts in the reader's language, with the blanks filled in.
type Words struct {
	Title       string
	Description string
	Intro       Text
}

// Text is words of more than one paragraph, with an empty line between them.
type Text string

func (t Text) Paragraphs() []string {
	paragraphs := []string{}
	for part := range strings.SplitSeq(string(t), "\n\n") {
		if part = strings.TrimSpace(part); part != "" {
			paragraphs = append(paragraphs, part)
		}
	}

	return paragraphs
}

// Describe puts a page's title, description, main address and share picture into its head, and gives its words back.
// The page works without them, so a problem is only reported.
func Describe(r *web.Request, key string, about About) Words {
	pages, err := Pages(r)
	if err != nil {
		r.Report(err)
		pages = BuiltIn
	}
	cfg, err := settings.Get(r)
	if err != nil {
		r.Report(err)
		cfg = settings.Defaults()
	}
	own, err := Overrides(r)
	if err != nil {
		r.Report(err)
	}
	override := own[about.Path]
	words := WordsOf(onto(pages[key], override), lang.Of(r), about.Values, cfg.Website)

	page := head.Head{
		Title: words.Title, TitleTemplate: "%s", Description: words.Description, Canonical: head.CanonicalURL(Address(r, about.Path)),
		Type: "website", SiteName: cfg.Website.NameEn, TwitterCard: "summary_large_image", Images: []head.Image{shareImage(r, cfg)},
	}
	if about.Thin || override.Hidden {
		page.Robots = "noindex"
	}
	if key == "home" {
		page.Schemas = site(r, cfg.Website)
		page.Meta = map[string]string{}
		for name, code := range map[string]string{"google-site-verification": cfg.Search.GoogleCode, "msvalidate.01": cfg.Search.BingCode} {
			if code != "" {
				page.Meta[name] = code
			}
		}
	}
	if len(about.Crumbs) > 0 {
		trail := jsonld.Breadcrumbs{}
		for _, c := range about.Crumbs {
			trail = append(trail, jsonld.Breadcrumb{Name: c.Name, URL: Address(r, c.Path)})
		}
		page.Schemas = append(page.Schemas, trail)
	}
	head.Merge(r, page)

	return words
}

// Address is the full address of a page or picture at the site's own domain, whichever domain the visitor came to.
func Address(r *web.Request, path string) string {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	if base == "" || !strings.HasPrefix(path, "/") {
		return urls.To(r, path)
	}

	return base + path
}

// WordsOf fills in a page's texts in one language.
func WordsOf(page models.SearchPage, language string, values Blanks, site settings.Website) Words {
	all := Blanks{"site": site.NameEn, "site_bn": site.NameBn}
	for name, value := range values {
		all[name] = value
	}
	title, description, intro := page.TitleEn, page.DescriptionEn, page.IntroEn
	if language == lang.Bangla {
		title, description, intro = page.TitleBn, page.DescriptionBn, page.IntroBn
	}

	return Words{Title: Fill(title, all), Description: Fill(description, all), Intro: Text(Fill(intro, all))}
}

func shareImage(r *web.Request, cfg settings.Settings) head.Image {
	image := head.Image{URL: Address(r, SharePicture), Alt: cfg.Website.NameEn, Width: ShareWidth, Height: ShareHeight}
	if own := catalog.MediaLinker(r)(&cfg.Search.Share); own != nil {
		image.URL = Address(r, *own)
	}

	return image
}

// site tells search engines and AI assistants which organisation this is, and its pages elsewhere.
func site(r *web.Request, website settings.Website) []head.Schema {
	home := Address(r, "/")
	who := jsonld.Organization{Name: website.NameEn, URL: home}
	if icon := catalog.MediaLinker(r)(new(website.Icon + "-512.png")); website.Icon != "" && icon != nil {
		who.Logo = Address(r, *icon)
	} else {
		who.Logo = Address(r, "/icons/icon-512.png")
	}
	for _, page := range []string{website.Facebook, website.YouTube} {
		if page != "" {
			who.SameAs = append(who.SameAs, page)
		}
	}

	// Search engines show one of these two names above the address.
	return []head.Schema{who, jsonld.Thing{"@type": "WebSite", "name": website.NameEn, "alternateName": website.NameBn, "url": home}}
}
