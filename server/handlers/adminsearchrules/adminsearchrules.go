// Package adminsearchrules sets what search engines and AI robots may read, and proves to Google and Bing whose site it is.
package adminsearchrules

import (
	"regexp"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/seo"
	"app/settings"
)

type Form struct {
	Samples      int      `json:"samples"`
	MinQuestions int      `json:"min_questions"`
	FreeLessons  int      `json:"free_lessons"`
	Blocked      []string `json:"blocked"`
	GoogleCode   string   `json:"google_code"`
	BingCode     string   `json:"bing_code"`
	Announce     bool     `json:"announce"`
}

// pasted is a code, alone or in the whole <meta> tag, which is what Google and Bing give to copy.
var pasted = regexp.MustCompile(`^\s*(?:<meta\s[^<>]*\bcontent\s*=\s*["'])?([A-Za-z0-9_=-]{10,120})(?:["'][^<>]*>)?\s*$`)

func codeIn(text string) string {
	if m := pasted.FindStringSubmatch(text); m != nil {
		return m[1]
	}

	return ""
}

func (f *Form) Rules() validation.Rules {
	code := rule.Message(rule.Regex(pasted.String()), "Paste the code or the whole tag, as you were given it.")

	return validation.For(f,
		rule.Field(&f.Samples, rule.Between(3, 50)),
		rule.Field(&f.MinQuestions, rule.Between(1, 100)),
		rule.Field(&f.FreeLessons, rule.Between(0, 20)),
		rule.Field(&f.Blocked, rule.Each(rule.In(seo.RobotKeys()...))),
		rule.Field(&f.GoogleCode, code),
		rule.Field(&f.BingCode, code),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Search
	cfg.Search.Samples, cfg.Search.MinQuestions, cfg.Search.Blocked = form.Samples, form.MinQuestions, form.Blocked
	cfg.Search.FreeLessons = form.FreeLessons
	cfg.Search.GoogleCode, cfg.Search.BingCode, cfg.Search.Announce = codeIn(form.GoogleCode), codeIn(form.BingCode), form.Announce
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "search.rules_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Search}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved. Robots read the new rules on their next visit.")

	return web.Back()
}
