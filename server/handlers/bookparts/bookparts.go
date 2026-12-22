// Package bookparts passes on small parts of a large textbook file, so a student reads it page by page. Google Drive
// does not preview PDFs over 100 MB. Nothing is stored: the book stays with its publisher.
package bookparts

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// MaxPart is the largest part one request may ask for, in bytes.
const MaxPart = 2 << 20

var driveFile = regexp.MustCompile(`^https://drive\.google\.com/file/d/([\w-]+)`)

// Part asks for the bytes from From up to and including To.
type Part struct {
	Version string `query:"version"`
	From    int64  `query:"from"`
	To      int64  `query:"to"`
}

func (p *Part) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Version, rule.Required, rule.In(models.StudyVersions...)),
		rule.Field(&p.From, rule.Min(0)),
		rule.Field(&p.To, rule.Min(0)),
	)
}

func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}
	part, err := r.Query[Part]()
	if err != nil {
		return web.Fail(err)
	}
	if part.To < part.From || part.To-part.From >= MaxPart {
		return web.Abort(http.StatusRequestedRangeNotSatisfiable)
	}
	file := ""
	for _, b := range subject.Books(part.Version) {
		if m := driveFile.FindStringSubmatch(b.URL); b.Version == part.Version && m != nil {
			file = m[1]
		}
	}
	if file == "" {
		return web.Abort(http.StatusNotFound)
	}

	res, err := httpclient.Timeout(25*time.Second).
		Header("Range", fmt.Sprintf("bytes=%d-%d", part.From, part.To)).
		QueryParam("id", file).QueryParam("export", "download").QueryParam("confirm", "t").
		Get(r, "https://drive.usercontent.google.com/download")
	var offline *httpclient.ConnectionError
	if errors.As(err, &offline) {
		return web.Abort(http.StatusBadGateway)
	}
	if err != nil {
		return web.Fail(err)
	}
	// Drive answers with a web page instead of the file when too many people opened it that day.
	if res.Status != http.StatusPartialContent || strings.HasPrefix(res.Header.Get("Content-Type"), "text/") {
		return web.Abort(http.StatusBadGateway)
	}

	return web.Text(string(res.Body)).
		WithHeader("Content-Type", "application/octet-stream").
		WithHeader("X-Book-Range", res.Header.Get("Content-Range")).
		WithHeader("Cache-Control", "private, max-age=604800")
}
