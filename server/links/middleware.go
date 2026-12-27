package links

import (
	"bytes"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Plain keeps the numbers in addresses, for the tests of everything else. The pages are still read, so a field that no
// table knows fails its test.
var Plain bool

// Seal turns the numbers of records in every page, answer and redirect of the website into letters. It wraps the
// middleware that renders the pages.
type Seal struct{}

func (Seal) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	s := From(r)
	if !Plain {
		for _, name := range []string{"Location", "X-Inertia-Redirect"} {
			if to := res.Header.Get(name); to != "" && !visited(r, to) {
				res.Header.Set(name, s.redirect(r, to))
			}
		}
	}

	start, end := 0, len(res.Body)
	switch kind, _, _ := strings.Cut(res.Header.Get("Content-Type"), ";"); kind {
	case "application/json":
	case "text/html":
		if start, end = embedded(res.Body); start < 0 {
			return res
		}
	default:
		return res
	}
	if start == end {
		return res
	}
	sealed, err := s.JSON(component(r, res.Body[start:end]), res.Body[start:end])
	if err != nil {
		if app := config.From(r).App; sealed == nil || app.Env == "testing" || app.Debug {
			return web.Fail(err)
		}
		slog.WarnContext(r, "a page shows the number of a record", "error", err)
	}
	if !Plain {
		res.Body = slices.Concat(res.Body[:start], sealed, res.Body[end:])
	}

	return res
}

// visited reports whether a redirect goes back to the address the browser says it came from. That address is the
// visitor's own words: sealing it would give anyone the letters of a number they made up.
func visited(r *web.Request, to string) bool {
	back := func(from string) bool {
		rest, ok := strings.CutPrefix(to, from)

		return ok && from != "" && (rest == "" || strings.ContainsAny(rest[:1], "?&#"))
	}

	return back(r.Header.Get("Referer")) || (r.HasSession() && back(r.Session().PreviousURL()))
}

func (s *Sealer) redirect(r *web.Request, to string) string {
	if root := r.Root(); strings.HasPrefix(to, root+"/") {
		return root + s.Path(to[len(root):])
	}

	return s.Path(to)
}

// embedded finds the props in a page that is loaded in full.
func embedded(body []byte) (start, end int) {
	const open = ` type="application/json">`
	at := bytes.Index(body, []byte(`<script data-page="`))
	if at < 0 {
		return -1, -1
	}
	begin := bytes.Index(body[at:], []byte(open))
	if begin < 0 {
		return -1, -1
	}
	start = at + begin + len(open)
	length := bytes.Index(body[start:], []byte("</script>"))
	if length < 0 {
		return -1, -1
	}

	return start, start + length
}

// component is the name of the page in an answer, or the route when it is not one.
func component(r *web.Request, body []byte) string {
	if rest, ok := bytes.CutPrefix(body, []byte(`{"component":"`)); ok {
		name, _, _ := bytes.Cut(rest, []byte(`"`))

		return string(name)
	}

	return r.Route().URI
}

// Open turns the letters in an address, a query and a form back into numbers for the handlers. A plain number in an
// address or a query does not open a page of the website, whoever asks.
type Open struct{}

func (Open) Handle(r *web.Request, next web.Next) *web.Response {
	if Plain {
		return next(r)
	}
	s := From(r)
	uri := r.Route().URI
	parts := strings.Split(uri, "/")
	for i, part := range parts {
		name, ok := param(part)
		if !ok {
			continue
		}
		kind := paramKind(strings.Join(parts[:i+1], "/"), name)
		if kind == "" || slices.Contains(plainParams, name) {
			continue
		}
		value := r.PathValue(name)
		if id, ok := s.Open(kind, value); ok {
			r.SetPathValue(name, strconv.FormatInt(id, 10))
			continue
		}
		if public[uri] {
			// A public address may carry a name after the letters.
			if letters, rest, ok := strings.Cut(value, "-"); ok {
				if id, ok := s.Open(kind, letters); ok {
					r.SetPathValue(name, strconv.FormatInt(id, 10)+"-"+rest)
				}
			}
			continue
		}

		return web.Abort(http.StatusNotFound)
	}
	for name, values := range r.URL.Query() {
		if (idField(name) || name == "ticket") && slices.ContainsFunc(values, func(v string) bool { return digits(v) && v != "0" }) {
			return web.Abort(http.StatusNotFound)
		}
	}
	r.Transform(func(_ string, value any) any {
		if text, ok := value.(string); ok && len(text) == size {
			if id, ok := s.OpenAny(text); ok {
				return strconv.FormatInt(id, 10)
			}
		}

		return value
	})

	return next(r)
}
