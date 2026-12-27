// Package adminaiservices is the admin page for AI: which services are on, whose key and whose money each one uses, how
// students get a key of their own, and the limits.
package adminaiservices

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

// Person is someone picked by name, with just enough of their contact to tell two people of one name apart.
type Person struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Contact string `json:"contact"`
}

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	saved := cfg.AIServices()
	var ids []int64
	secrets := map[string]string{}
	for _, name := range settings.AIServiceNames {
		ids = append(ids, saved.Get(name).People...)
		secrets[name] = hint(key(&cfg, name))
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	spent, err := ai.MonthDollars(r)
	if err != nil {
		return web.Fail(err)
	}
	tokens, err := ai.MonthTokens(r)
	if err != nil {
		return web.Fail(err)
	}
	env := services.From(r).EnvAI

	return inertia.Render("Admin/AIServices", inertia.Props{
		"settings": public(cfg),
		"secrets":  secrets,
		"people":   persons(users),
		"env": map[string]any{
			"groq": env.GroqKey != "", "gemini": env.GeminiKey != "", "groq_models": env.GroqModels, "gemini_models": env.GeminiModels,
		},
		"claudeModels": ai.ClaudeModels,
		"month":        map[string]any{"dollars": spent, "tokens": tokens},
		"modelProblems": map[string]string{
			"groq_models": groqModelProblem(cfg.GroqModels), "gemini_models": geminiModelProblem(cfg.GeminiModels),
		},
	})
}

// Form is the page. A key left empty keeps the saved one; Clear lists the keys to remove.
type Form struct {
	StudentAI        bool                `json:"student_ai"`
	AIPracticePerDay int                 `json:"ai_practice_per_day"`
	TutorPerDay      int                 `json:"tutor_per_day"`
	AIMonthlyTokens  int                 `json:"ai_monthly_tokens"`
	GroqKey          string              `json:"groq_key"`
	GeminiKey        string              `json:"gemini_key"`
	ClaudeKey        string              `json:"claude_key"`
	GroqModels       []string            `json:"groq_models"`
	GeminiModels     []string            `json:"gemini_models"`
	ClaudeModel      string              `json:"claude_model"`
	ClaudeDollars    float64             `json:"claude_monthly_dollars"`
	TakaPerDollar    float64             `json:"taka_per_dollar"`
	Services         settings.AIServices `json:"services"`
	Clear            []string            `json:"clear"`
}

func (f *Form) Rules() validation.Rules {
	var claude []string
	for _, m := range ai.ClaudeModels {
		claude = append(claude, m.ID)
	}
	fields := []validation.FieldRules{
		rule.Field(&f.AIPracticePerDay, rule.Between(0, 1000)),
		rule.Field(&f.TutorPerDay, rule.Between(0, 1000)),
		rule.Field(&f.AIMonthlyTokens, rule.Between(0, 2_000_000_000)),
		rule.Field(&f.GroqKey, rule.Max(500)),
		rule.Field(&f.GeminiKey, rule.Max(500)),
		rule.Field(&f.ClaudeKey, rule.Max(500)),
		rule.Field(&f.GroqModels, rule.Max(10), rule.Each(rule.Max(60))),
		rule.Field(&f.GeminiModels, rule.Max(10), rule.Each(rule.Max(60))),
		rule.Field(&f.ClaudeModel, rule.Required, rule.In(claude...)),
		rule.Field(&f.ClaudeDollars, rule.Between(1, 10_000)),
		rule.Field(&f.TakaPerDollar, rule.Between(1, 10_000)),
		rule.Field(&f.Clear, rule.Each(rule.In(settings.Groq, settings.Gemini, settings.Claude))),
	}
	for _, s := range []*settings.AIService{&f.Services.Groq, &f.Services.Gemini, &f.Services.Claude} {
		shown := s.On && s.OwnKeys
		fields = append(fields,
			rule.Field(&s.People, rule.Max(500)),
			rule.Field(&s.PerDay, rule.Between(0, 10_000)),
			rule.Field(&s.KeyURL, rule.When(shown, rule.Required), rule.Max(300), rule.When(s.KeyURL != "", rule.URLSchemes("https"))),
			rule.Field(&s.StepsEn, rule.When(shown, rule.Required), rule.Max(2000)),
			rule.Field(&s.StepsBn, rule.When(shown, rule.Required), rule.Max(2000)),
		)
	}

	return validation.For(f, fields...)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	old, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	next := old
	next.StudentAI, next.AIPracticePerDay, next.TutorPerDay = form.StudentAI, form.AIPracticePerDay, form.TutorPerDay
	next.AIMonthlyTokens, next.ClaudeMonthlyDollars, next.TakaPerDollar = form.AIMonthlyTokens, form.ClaudeDollars, form.TakaPerDollar
	next.GroqModels, next.GeminiModels, next.ClaudeModel = form.GroqModels, form.GeminiModels, form.ClaudeModel
	// A wrong name saved before this check is shown on the page, and does not stop someone saving another setting.
	if problem := groqModelProblem(next.GroqModels); problem != "" && !slices.Equal(next.GroqModels, old.GroqModels) {
		return web.Invalid("groq_models", problem)
	}
	if problem := geminiModelProblem(next.GeminiModels); problem != "" && !slices.Equal(next.GeminiModels, old.GeminiModels) {
		return web.Invalid("gemini_models", problem)
	}
	for name, typed := range map[string]string{settings.Groq: form.GroqKey, settings.Gemini: form.GeminiKey, settings.Claude: form.ClaudeKey} {
		typed = strings.TrimSpace(typed)
		switch {
		case slices.Contains(form.Clear, name):
			*keyBox(&next, name) = ""
		case typed != "":
			if problem := actions.AIKeyProblem(name, typed); problem != "" {
				return web.Invalid(name+"_key", problem)
			}
			*keyBox(&next, name) = typed
		}
	}
	for _, name := range settings.AIServiceNames {
		s := form.Services.Get(name)
		// Accounts that are gone leave the list by themselves.
		if s.People, err = model.Query[models.User]().WhereIn("id", s.People).OrderBy("id").Pluck[int64](r, "id"); err != nil {
			return web.Fail(err)
		}
		if s.People == nil {
			s.People = []int64{}
		}
	}
	next.AI = &form.Services
	next.ShareSiteAI = form.Services.Groq.Students

	if err := settings.Save(r, next, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.ai_updated", "settings", 0, changes(old, next)); err != nil {
		return web.Fail(err)
	}

	// The page says it was saved beside its Save button, and keeps saying so.
	return web.Back()
}

type Search struct {
	Q string `json:"q"`
}

// People finds people by name, email or phone, to let them use a service.
func People(r *web.Request) *web.Response {
	q, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	text := strings.TrimSpace(q.Q)
	if len([]rune(text)) < 2 {
		return web.JSON(map[string]any{"people": []Person{}})
	}
	like := "%" + text + "%"
	users, err := model.Query[models.User]().WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
		return q.WhereLike("name", like, false).OrWhereLike("email", like, false).OrWhereLike("phone", like, false)
	}).OrderBy("name").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"people": persons(users)})
}

type Test struct {
	Service string `json:"service"`
}

func (f *Test) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Service, rule.Required, rule.In(settings.Groq, settings.Gemini, settings.Claude)))
}

// CheckKey sends one tiny request with the site's saved key, also while the service is still off.
func CheckKey(r *web.Request) *web.Response {
	form, err := r.Validate[Test]()
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AIFor(r, func(name string, _ settings.AIService) bool { return name == form.Service })
	if err != nil {
		return web.Fail(err)
	}
	name := actions.AIServiceTitles[form.Service]
	if !client.Configured() {
		return web.Invalid(form.Service+"_key", "Save a "+name+" key first, then test it.")
	}
	took, err := client.Ping(r, nil)
	if err != nil {
		inertia.Flash(r, "error", name+" did not answer: "+err.Error())
	} else {
		inertia.Flash(r, "toast", name+" works ("+took.Round(100*time.Millisecond).String()+").")
	}

	return web.Back()
}

func persons(users []models.User) []Person {
	list := []Person{}
	for _, u := range users {
		contact := ""
		if u.Phone != nil && *u.Phone != "" {
			contact = "…" + (*u.Phone)[max(0, len(*u.Phone)-4):]
		} else if u.Email != nil {
			if name, domain, ok := strings.Cut(*u.Email, "@"); ok {
				contact = string([]rune(name)[:min(2, len([]rune(name)))]) + "…@" + domain
			}
		}
		list = append(list, Person{ID: u.ID, Name: u.Name, Role: string(u.Role), Contact: contact})
	}

	return list
}

func keyBox(s *settings.Settings, service string) *string {
	switch service {
	case settings.Groq:
		return &s.GroqKey
	case settings.Gemini:
		return &s.GeminiKey
	default:
		return &s.ClaudeKey
	}
}

func key(s *settings.Settings, service string) string { return *keyBox(s, service) }

// hint shows enough of a saved key to recognise it.
func hint(key string) string {
	if key == "" {
		return ""
	}

	return "••••" + key[max(0, len(key)-4):]
}

// public is what the page and the audit log see: everything but the keys.
func public(s settings.Settings) map[string]any {
	return map[string]any{
		"student_ai":             s.StudentAI,
		"ai_practice_per_day":    s.AIPracticePerDay,
		"tutor_per_day":          s.TutorPerDay,
		"ai_monthly_tokens":      s.AIMonthlyTokens,
		"groq_models":            s.GroqModels,
		"gemini_models":          s.GeminiModels,
		"claude_model":           s.ClaudeModel,
		"claude_monthly_dollars": s.ClaudeMonthlyDollars,
		"taka_per_dollar":        s.TakaPerDollar,
		"services":               s.AIServices(),
	}
}

// changes lists what an admin changed for the audit log, never the keys themselves.
func changes(old, next settings.Settings) map[string]any {
	before, after := public(old), public(next)
	was, is := old.AIServices(), next.AIServices()
	for _, name := range settings.AIServiceNames {
		before[name], after[name] = *was.Get(name), *is.Get(name)
	}
	delete(after, "services")
	out := map[string]any{}
	for field, value := range after {
		if !reflect.DeepEqual(before[field], value) && fmt.Sprint(before[field]) != fmt.Sprint(value) {
			out[field] = map[string]any{"from": before[field], "to": value}
		}
	}
	for _, name := range settings.AIServiceNames {
		if key(&old, name) != key(&next, name) {
			out[name+"_key"] = "changed"
		}
	}

	return out
}

var (
	groqModel   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)
	geminiModel = regexp.MustCompile(`^(gemini|gemma)-[a-z0-9.-]+$`)
)

// groqModelProblem says what is wrong with the first line that cannot be a Groq model id, such as a model's display
// name; empty when every line can be one.
func groqModelProblem(models []string) string {
	return modelProblem(models, "Groq", "openai/gpt-oss-120b", func(id string) bool {
		return groqModel.MatchString(id) && !geminiModel.MatchString(id)
	})
}

// geminiModelProblem is groqModelProblem for Gemini.
func geminiModelProblem(models []string) string {
	return modelProblem(models, "Gemini", "gemini-flash-latest", geminiModel.MatchString)
}

func modelProblem(models []string, provider, example string, valid func(id string) bool) string {
	for _, id := range models {
		if id = strings.TrimSpace(id); id != "" && !valid(id) {
			return fmt.Sprintf("“%s” is not a %s model ID, so %s cannot use it. An ID has no spaces and looks like %s. "+
				"If you are not sure, leave this box empty.", id, provider, provider, example)
		}
	}

	return ""
}
