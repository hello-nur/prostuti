// Package bookparts passes on small parts of a large textbook file, so a student reads it page by page without loading
// all of it. The parts come from our own copy when we keep one, else from the publisher's file on Google Drive.
package bookparts

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// MaxPart is the largest part one request may ask for, in bytes.
const MaxPart = 2 << 20

// Part asks for the bytes from From up to and including To.
type Part struct {
	Version string `json:"version"`
	From    int64  `json:"from"`
	To      int64  `json:"to"`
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
	books := subject.Books(part.Version)
	if len(books) == 0 || books[0].Version != part.Version {
		return web.Abort(http.StatusNotFound)
	}
	if res, err := fromCopy(r, subject.BookCopy(part.Version), part); err != nil {
		return web.Fail(err)
	} else if res != nil {
		return res
	}
	file := books[0].DriveID()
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

	return bytes(res.Body, res.Header.Get("Content-Range"))
}

// fromCopy answers with the part of our own copy, or nil when we keep none.
func fromCopy(r *web.Request, path string, part Part) (*web.Response, error) {
	file, err := storage.ReadStream(r, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	last := min(part.To, file.Size-1)
	if part.From > last {
		return web.Abort(http.StatusRequestedRangeNotSatisfiable), nil
	}
	if _, err := file.Seek(part.From, io.SeekStart); err != nil {
		return nil, err
	}
	body := make([]byte, last-part.From+1)
	if _, err := io.ReadFull(file, body); err != nil {
		return nil, err
	}

	return bytes(body, fmt.Sprintf("bytes %d-%d/%d", part.From, last, file.Size)), nil
}

func bytes(body []byte, span string) *web.Response {
	return web.Text(string(body)).
		WithHeader("Content-Type", "application/octet-stream").
		WithHeader("X-Book-Range", span).
		WithHeader("Cache-Control", "private, max-age=604800")
}
