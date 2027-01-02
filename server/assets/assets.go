// Package assets sends the built scripts and styles compressed, and lets browsers keep them.
package assets

import (
	"cmp"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

const (
	built = "/build/"
	// hashed files have their content's hash in the name, so what a browser kept is never out of date.
	hashed = built + "assets/"
	year   = "public, max-age=31536000, immutable"
	week   = "public, max-age=604800"
)

// kept are the other files browsers need not ask for again, and for how long. A new logo or icon gets a new random name,
// but a picture in public/images keeps its name: give it another one when a change must show at once.
var kept = []struct{ folder, control string }{{"/storage/site/", year}, {"/images/", week}}

// encodings are the compressed copies that the build puts beside a file, the smallest first.
var encodings = []struct{ name, extension string }{{"br", ".br"}, {"gzip", ".gz"}}

// Middleware answers a request for a built file with its compressed copy when there is one that the browser reads, and
// tells browsers how long to keep the site's files.
type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	name := r.URL.Path
	if path.Clean(name) != name || r.Method != http.MethodGet && r.Method != http.MethodHead {
		return next(r)
	}
	if !strings.HasPrefix(name, built) {
		return keep(next(r), name)
	}

	res := compressed(r, name)
	if res == nil {
		res = next(r)
	}
	if status := cmp.Or(res.Status, http.StatusOK); status == http.StatusOK && strings.HasPrefix(name, hashed) {
		res.WithHeader("Cache-Control", year)
	}

	return res.WithHeader("Vary", "Accept-Encoding")
}

func keep(res *web.Response, name string) *web.Response {
	if status := cmp.Or(res.Status, http.StatusOK); status != http.StatusOK && status != http.StatusNotModified {
		return res
	}
	for _, k := range kept {
		if strings.HasPrefix(name, k.folder) {
			return res.WithHeader("Cache-Control", k.control)
		}
	}

	return res
}

func compressed(r *web.Request, name string) *web.Response {
	accepted := r.Header.Get("Accept-Encoding")
	for _, e := range encodings {
		if !accepts(accepted, e.name) {
			continue
		}
		file := config.From(r).App.PublicPath(name + e.extension)
		if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
			continue
		}

		return web.File(file).
			WithHeader("Content-Type", cmp.Or(mime.TypeByExtension(path.Ext(name)), "application/octet-stream")).
			WithHeader("Content-Encoding", e.name)
	}

	return nil
}

// accepts reads an Accept-Encoding header, such as "gzip, br;q=0".
func accepts(header, encoding string) bool {
	for part := range strings.SplitSeq(header, ",") {
		name, weight, _ := strings.Cut(part, ";")
		if strings.TrimSpace(name) == encoding {
			return strings.Trim(strings.ReplaceAll(weight, " ", ""), "0.") != "q="
		}
	}

	return false
}
