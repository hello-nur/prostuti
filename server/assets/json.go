package assets

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

// smallest is the size in bytes under which compressing an answer saves nothing.
const smallest = 1024

// JSON compresses the data of a page or of the app. Web servers such as nginx compress only HTML unless told otherwise,
// so opening a page from a link, which asks for its data alone, took several times longer than it had to.
type JSON struct{}

func (JSON) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if len(res.Body) < smallest || cmp.Or(res.Status, http.StatusOK) == http.StatusPartialContent ||
		!strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") || res.Header.Get("Content-Encoding") != "" {
		return res
	}
	res.Header.Add("Vary", "Accept-Encoding")
	if !accepts(r.Header.Get("Accept-Encoding"), "gzip") {
		return res
	}

	var small bytes.Buffer
	w, _ := gzip.NewWriterLevel(&small, gzip.BestSpeed)
	w.Write(res.Body) // Writing to memory cannot fail.
	w.Close()
	res.Body = small.Bytes()

	return res.WithHeader("Content-Encoding", "gzip")
}
