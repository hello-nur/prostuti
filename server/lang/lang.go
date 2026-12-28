// Package lang shows each person one language, Bangla or English. Pages hold their own text (resources/js/lang/bn.ts);
// this package picks the language of a request and puts the messages that handlers send into it.
package lang

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/inertia"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

const (
	Bangla  = "bn"
	English = "en"
	// Cookie remembers a visitor's choice before they sign in.
	Cookie = "prostuti_language"
)

var Languages = []string{Bangla, English}

// staffPaths are written in English only.
var staffPaths = []string{"/admin", "/staff", "/two-factor"}

// Of is the language of the page r asks for: the person's own choice, then this browser's, then the admin's default.
func Of(r *web.Request) string {
	for _, path := range staffPaths {
		if r.URL.Path == path || strings.HasPrefix(r.URL.Path, path+"/") {
			return English
		}
	}
	if user := models.CurrentUser(r); user != nil && user.Language != nil {
		return *user.Language
	}
	if chosen := r.CookieValue(Cookie); slices.Contains(Languages, chosen) {
		return chosen
	}
	if cfg, err := settings.Get(r); err == nil && cfg.Portal.Language == English {
		return English
	}

	return Bangla
}

// Text puts a message into r's language. A message is either "English · বাংলা", or English listed in messages.go; one
// that is neither stays as it is.
// The site's own name in it is the one an admin gave the site.
func Text(r *web.Request, message string) string {
	language := Of(r)
	text := In(language, message)
	if !strings.Contains(message, "Prostuti") {
		return text
	}
	cfg, err := settings.Get(r)
	switch {
	case err != nil:
		return text
	case language == Bangla && isBangla(text):
		return cfg.Website.Bn(text)
	}

	return cfg.Website.En(text)
}

// In is Text for a language that is already known.
func In(language, message string) string {
	parts := strings.Split(message, " · ")
	if first := slices.IndexFunc(parts, isBangla); first > 0 {
		if language == Bangla {
			return strings.Join(parts[first:], " · ")
		}
		return strings.Join(parts[:first], " · ")
	}
	if language == Bangla {
		if text, ok := translate(message); ok {
			return text
		}
	}

	return message
}

// BanglaPage tells whether r comes from the website in Bangla. Names saved for later, such as a test's title, follow it;
// the app keeps the English ones it has always had.
func BanglaPage(r *web.Request) bool {
	return !strings.HasPrefix(r.URL.Path, "/api/") && Of(r) == Bangla
}

// Flash is inertia.Flash for a message a student reads.
func Flash(r *web.Request, key, message string) { inertia.Flash(r, key, Text(r, message)) }

// Errors is the page's validation errors, each field's first message, in r's language.
func Errors(r *web.Request) inertia.Func {
	return func(context.Context) (any, error) {
		errors := map[string]string{}
		if !r.HasSession() {
			return errors, nil
		}
		for field, messages := range r.Session().ErrorBags()[session.DefaultBag].All() {
			if len(messages) > 0 {
				errors[field] = Text(r, messages[0])
			}
		}

		return errors, nil
	}
}

// Day writes a day in Bangladesh time, such as "2 January" or "2 জানুয়ারি".
func Day(r *web.Request, at time.Time) string {
	at = at.In(actions.Dhaka)
	if Of(r) == Bangla {
		return actions.BanglaDay(at)
	}

	return at.Format("2 January")
}

func isBangla(text string) bool {
	return strings.ContainsFunc(text, func(c rune) bool { return unicode.Is(unicode.Bengali, c) })
}

type pattern struct {
	match *regexp.Regexp
	bn    string
}

var patterns = compile()

// compile turns "You joined {0}." into a pattern whose blanks fill the same blanks in the Bangla text.
func compile() []pattern {
	blank := regexp.MustCompile(`\\\{\d\\\}`)
	list := make([]pattern, len(withBlanks))
	for i, m := range withBlanks {
		list[i] = pattern{regexp.MustCompile("^" + blank.ReplaceAllString(regexp.QuoteMeta(m[0]), "(.+?)") + "$"), m[1]}
	}

	return list
}

func translate(message string) (string, bool) {
	key := strings.TrimSuffix(message, ".")
	if key == "" {
		return "", false
	}
	for _, k := range []string{key, strings.ToLower(key[:1]) + key[1:]} {
		if text, ok := messages[k]; ok {
			return text, true
		}
	}
	for _, p := range patterns {
		if found := p.match.FindStringSubmatch(message); found != nil {
			text := p.bn
			for i, value := range found[1:] {
				text = strings.ReplaceAll(text, "{"+string(rune('0'+i))+"}", value)
			}
			return text, true
		}
	}

	return "", false
}
