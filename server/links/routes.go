package links

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"go.laravel.com/web"
)

// A pattern is the address of a route, in parts, with what its parameters count.
type pattern struct {
	parts  []string
	kinds  []Kind
	public bool
}

// pages are the site's own pages that have a record in their address, by how many parts that has.
var pages atomic.Pointer[map[int][]pattern]

// used are the routes that Use got.
var used atomic.Pointer[[]web.Route]

// Use takes the site's routes, so the addresses in notifications, redirects and props can be sealed. The routes of the
// app's API are left out: they keep the numbers.
func Use(routes []web.Route) {
	used.Store(&routes)
	found := map[int][]pattern{}
	for _, route := range routes {
		if !slices.Contains(route.Methods, http.MethodGet) || strings.HasPrefix(route.URI, "/api/") {
			continue
		}
		p := pattern{parts: strings.Split(route.URI, "/"), public: public[route.URI]}
		p.kinds = make([]Kind, len(p.parts))
		for i, part := range p.parts {
			if name, ok := param(part); ok {
				p.kinds[i] = paramKind(strings.Join(p.parts[:i+1], "/"), name)
			}
		}
		if slices.ContainsFunc(p.kinds, func(k Kind) bool { return k != "" }) {
			found[len(p.parts)] = append(found[len(p.parts)], p)
		}
	}
	pages.Store(&found)
}

func param(part string) (string, bool) {
	name, ok := strings.CutPrefix(part, "{")

	return strings.TrimSuffix(name, "}"), ok
}

// matches reports whether an address with numbers is one of the pattern's.
func (p pattern) matches(parts []string) bool {
	for i, part := range parts {
		if p.kinds[i] != "" {
			if !digits(part) {
				return false
			}
		} else if _, any := param(p.parts[i]); !any && p.parts[i] != part {
			return false
		}
	}

	return true
}

// Undeclared lists the site's routes with a parameter that no table of this package knows, for a test.
func Undeclared() []string {
	var missing []string
	for _, route := range *used.Load() {
		parts := strings.Split(route.URI, "/")
		if len(parts) > 1 && parts[1] == "api" {
			continue
		}
		for i, part := range parts {
			name, ok := param(part)
			if !ok || slices.Contains(plainParams, name) {
				continue
			}
			if _, ok := paramsOf[strings.Join(parts[:i+1], "/")]; !ok && params[name] == "" {
				missing = append(missing, route.URI)
			}
		}
	}

	return missing
}

// Path seals the numbers in the address of one of the site's own pages, for what is not a page's prop or a redirect, such
// as an email. Any other address stays as it is.
func Path(ctx context.Context, address string) string {
	if Plain {
		return address
	}

	return From(ctx).Path(address)
}

// AppPath is Path for the app, which opens a few pages itself by their number and the rest on the website.
func AppPath(ctx context.Context, address string) string {
	for _, own := range []string{"/battles/", "/chats/", "/groups/"} {
		if rest, ok := strings.CutPrefix(address, own); ok && digits(rest) {
			return address
		}
	}

	return Path(ctx, address)
}

// Number reads the number of a record that staff typed or pasted: its letters, or the number itself. It is 0 for any
// other text.
func Number(ctx context.Context, kind Kind, text string) int64 {
	text = strings.TrimPrefix(strings.TrimSpace(text), "#")
	if id, ok := From(ctx).Open(kind, text); ok {
		return id
	}
	id, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0
	}

	return id
}

// Path seals the numbers in the address of one of the site's own pages.
func (s *Sealer) Path(address string) string {
	if !strings.HasPrefix(address, "/") {
		return address
	}
	end := strings.IndexAny(address, "?#")
	if end < 0 {
		end = len(address)
	}
	path := address[:end]
	if all := pages.Load(); all != nil && strings.ContainsAny(path, "0123456789") {
		parts := strings.Split(path, "/")
		for _, p := range (*all)[len(parts)] {
			if p.public || !p.matches(parts) {
				continue
			}
			for i, kind := range p.kinds {
				if kind != "" {
					id, _ := strconv.ParseInt(parts[i], 10, 64)
					parts[i] = s.Seal(kind, id)
				}
			}
			path = strings.Join(parts, "/")
			break
		}
	}

	return path + s.query(address[end:])
}

// query seals the numbers of records in a query, leaving the rest as it was written.
func (s *Sealer) query(text string) string {
	if !strings.HasPrefix(text, "?") {
		return text
	}
	query, fragment, cut := strings.Cut(text[1:], "#")
	pairs := strings.Split(query, "&")
	for i, pair := range pairs {
		name, value, _ := strings.Cut(pair, "=")
		if kind := fields[strings.TrimSuffix(name, "_id")]; kind != "" && (idField(name) || name == "ticket") && digits(value) {
			id, _ := strconv.ParseInt(value, 10, 64)
			pairs[i] = name + "=" + s.Seal(kind, id)
		}
	}
	text = "?" + strings.Join(pairs, "&")
	if cut {
		text += "#" + fragment
	}

	return text
}
