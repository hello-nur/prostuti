// Package manifests tells phones and computers how to install the website as an app: its name, icons and shortcuts.
package manifests

import (
	"cmp"

	"go.laravel.com/web"

	"app/look"
	"app/settings"
)

type icon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}

type shortcut struct {
	Name  string `json:"name"`
	URL   string `json:"url"`
	Icons []icon `json:"icons"`
}

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	site := cfg.Website
	name := site.NameEn
	if site.NameBn != "" && site.NameBn != name {
		name += " · " + site.NameBn
	}
	small := icon{Src: look.Icon(r, site, "192"), Sizes: "192x192", Type: "image/png"}

	return web.JSON(map[string]any{
		"name":             name,
		"short_name":       site.NameEn,
		"description":      cmp.Or(site.TaglineEn, settings.DefaultWebsite().TaglineEn),
		"lang":             "en",
		"start_url":        "/dashboard?source=installed",
		"scope":            "/",
		"display":          "standalone",
		"background_color": "#ffffff",
		"theme_color":      "#3fbf8f",
		"icons": []icon{
			small,
			{Src: look.Icon(r, site, "512"), Sizes: "512x512", Type: "image/png"},
			{Src: look.Icon(r, site, "maskable"), Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
		},
		"shortcuts": []shortcut{
			{Name: "Daily Dose", URL: "/today", Icons: []icon{small}},
			{Name: "Practise offline", URL: "/offline.html", Icons: []icon{small}},
		},
	}).WithHeader("Content-Type", "application/manifest+json")
}
