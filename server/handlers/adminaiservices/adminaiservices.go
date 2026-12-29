// Package adminaiservices is the admin page for AI: which services are on, whose key and whose money each one uses, how
// students get a key of their own, and the limits.
package adminaiservices

import (
	"crypto/rand"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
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
	var ids []int64
	secrets, dollars := map[string]string{}, map[string]float64{}
	for _, service := range cfg.AllAI() {
		ids = append(ids, service.People...)
		secrets[service.Key] = hint(key(&cfg, service.Key))
		if settings.SiteWork(service.Key) {
			continue
		}
		if dollars[service.Key], err = ai.MonthDollars(r, service.Key); err != nil {
			return web.Fail(err)
		}
	}
	for _, p := range cfg.AILimits.People {
		ids = append(ids, p.ID)
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).OrderBy("name").Get(r)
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
		"month":        map[string]any{"dollars": dollars, "tokens": tokens},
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
	Limits           Limits              `json:"ai_limits"`
	TextOnly         bool                `json:"ai_text_only"`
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
	Added            []Added             `json:"added"`
	// Remove lists the added services to delete. One that is only missing from Added stays, because someone else may have
	// added it after this page was opened.
	Remove []string `json:"remove"`
	// Parts are the services chosen for parts of the site, by ai.Parts.
	Parts map[string][]string `json:"ai_parts"`
}

// Limits is how many requests people may send on the site's keys in 24 hours, for all AI together.
type Limits struct {
	Students int     `json:"students"`
	Plus     int     `json:"plus"`
	Teachers int     `json:"teachers"`
	People   []Limit `json:"people"`
}

// Limit is one person's own limit.
type Limit struct {
	ID     int64 `json:"id"`
	PerDay int   `json:"per_day"`
}

func (l *Limit) Rules() validation.Rules {
	return validation.For(l, rule.Field(&l.PerDay, rule.Between(0, 10_000)))
}

// Added is one service an admin added. A new one has no Key yet, and only a new one can set its Address.
type Added struct {
	Key string `json:"key"`
	// Ref is what the page calls a new one, so that Parts can name it in the same save.
	Ref            string             `json:"ref"`
	Title          string             `json:"title"`
	Address        string             `json:"address"`
	Model          string             `json:"model"`
	MoreModels     []string           `json:"more_models"`
	Photos         bool               `json:"photos"`
	Input          float64            `json:"input"`
	Output         float64            `json:"output"`
	MonthlyDollars float64            `json:"monthly_dollars"`
	NoKey          bool               `json:"no_key"`
	APIKey         string             `json:"api_key"`
	ClearKey       bool               `json:"clear_key"`
	Service        settings.AIService `json:"service"`
}

// most is how many services an admin can add.
const most = 20

func (f *Form) Rules() validation.Rules {
	var claude []string
	for _, m := range ai.ClaudeModels {
		claude = append(claude, m.ID)
	}
	fields := []validation.FieldRules{
		rule.Field(&f.AIPracticePerDay, rule.Between(0, 1000)),
		rule.Field(&f.TutorPerDay, rule.Between(0, 1000)),
		rule.Field(&f.AIMonthlyTokens, rule.Between(0, 2_000_000_000)),
		rule.Field(&f.Limits.Students, rule.Between(0, 10_000)),
		rule.Field(&f.Limits.Plus, rule.Between(0, 10_000)),
		rule.Field(&f.Limits.Teachers, rule.Between(0, 10_000)),
		rule.Field(&f.Limits.People, rule.Max(500)),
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
	fields = append(fields, rule.Field(&f.Added, rule.Max(most)))
	for _, service := range []*settings.AIService{&f.Services.Groq, &f.Services.Gemini, &f.Services.Claude} {
		fields = append(fields, serviceRules(service)...)
	}

	return validation.For(f, fields...)
}

func (a *Added) Rules() validation.Rules {
	paid := !a.Service.Free

	return validation.For(a, append(serviceRules(&a.Service),
		rule.Field(&a.Ref, rule.Max(40)),
		rule.Field(&a.Title, rule.Required, rule.Max(40)),
		rule.Field(&a.Address, rule.Required, rule.Max(200)),
		rule.Field(&a.Model, rule.Required, rule.Max(100), rule.Regex(`^\S*$`)),
		rule.Field(&a.MoreModels, rule.Max(4), rule.Each(rule.Max(100), rule.Regex(`^\S*$`))),
		rule.Field(&a.APIKey, rule.Max(500)),
		// A paid service without its prices would never reach its limit.
		rule.Field(&a.Input, rule.When(paid, rule.Between(0.001, 1000))),
		rule.Field(&a.Output, rule.When(paid, rule.Between(0.001, 1000))),
		rule.Field(&a.MonthlyDollars, rule.When(paid, rule.Between(1, 10_000))),
	)...)
}

func serviceRules(s *settings.AIService) []validation.FieldRules {
	shown := s.On && s.OwnKeys

	return []validation.FieldRules{
		rule.Field(&s.People, rule.Max(500)),
		rule.Field(&s.PerDay, rule.Between(0, 10_000)),
		rule.Field(&s.KeyURL, rule.When(shown, rule.Required), rule.Max(300), rule.When(s.KeyURL != "", rule.URLSchemes("https"))),
		rule.Field(&s.StepsEn, rule.When(shown, rule.Required), rule.Max(2000)),
		rule.Field(&s.StepsBn, rule.When(shown, rule.Required), rule.Max(2000)),
	}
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
		typed = actions.CleanAIKey(typed)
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
	refs, field, problem := added(&next, form)
	if problem != "" {
		return web.Invalid(field, problem)
	}
	listed := []*settings.AIService{&form.Services.Groq, &form.Services.Gemini, &form.Services.Claude}
	for i := range next.AddedAI {
		listed = append(listed, &next.AddedAI[i].Service)
	}
	for _, s := range listed {
		// Accounts that are gone leave the list by themselves.
		if s.People, err = model.Query[models.User]().WhereIn("id", s.People).OrderBy("id").Pluck[int64](r, "id"); err != nil {
			return web.Fail(err)
		}
		if s.People == nil {
			s.People = []int64{}
		}
	}
	if next.AILimits, err = limits(r, form.Limits); err != nil {
		return web.Fail(err)
	}
	if next.AIParts, field, problem = parts(next, form.Parts, refs); problem != "" {
		return web.Invalid(field, problem)
	}
	next.AITextOnly = form.TextOnly
	next.AI = &form.Services
	next.ShareSiteAI = form.Services.Groq.Students

	if err := settings.Save(r, next, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if len(form.Remove) > 0 {
		// Students' keys go with the service, because nothing can use them any more.
		if _, err := model.Query[models.AddedAIKey]().WhereIn("service", form.Remove).Delete(r); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.Audit(r, "settings.ai_updated", "settings", 0, changes(old, next)); err != nil {
		return web.Fail(err)
	}

	// The page says it was saved beside its Save button, and keeps saying so.
	return web.Back()
}

// mostChosen is how many services a part can have: one, and another for when that one cannot answer.
const mostChosen = 2

// parts checks the services chosen for parts of the site. A service that is gone leaves the list, and a part without any
// goes back to automatic. A page that was open since before there was a choice sends none, and changes nothing. refs are the
// keys that new services just got, by what the page calls them.
func parts(next settings.Settings, typed map[string][]string, refs map[string]string) (list map[string][]string, field, problem string) {
	if typed == nil {
		typed = next.AIParts
	}
	list = map[string][]string{}
	for part, names := range typed {
		field := "ai_parts." + part
		if !slices.Contains(ai.Parts, part) {
			return nil, field, "This part of the site does not exist."
		}
		var there []string
		for _, name := range names {
			if key, isNew := refs[name]; isNew {
				name = key
			}
			if _, found := next.FindAI(name); found && !slices.Contains(there, name) {
				there = append(there, name)
			}
		}
		if len(there) > mostChosen {
			return nil, field, fmt.Sprintf("Choose up to %d services.", mostChosen)
		}
		if len(there) > 0 {
			list[part] = there
		}
	}

	return list, "", ""
}

// moreModels are the models a free service falls back on. A paid one has none: its prices are for one model.
func moreModels(a settings.AddedAI, typed []string) []string {
	list := []string{}
	for _, id := range typed {
		if id = strings.TrimSpace(id); id != "" && id != a.Model && !slices.Contains(list, id) && a.Service.Free {
			list = append(list, id)
		}
	}

	return list
}

// limits leaves out accounts that are gone and anyone listed twice.
func limits(r *web.Request, typed Limits) (settings.AILimits, error) {
	perDay := map[int64]int{}
	ids := []int64{}
	for _, p := range typed.People {
		perDay[p.ID] = p.PerDay
		ids = append(ids, p.ID)
	}
	there, err := model.Query[models.User]().WhereIn("id", ids).OrderBy("id").Pluck[int64](r, "id")
	next := settings.AILimits{Students: typed.Students, Plus: typed.Plus, Teachers: typed.Teachers, People: []settings.PersonLimit{}}
	for _, id := range there {
		next.People = append(next.People, settings.PersonLimit{ID: id, PerDay: perDay[id]})
	}

	return next, err
}

// added puts the services an admin added, changed and removed into the settings. When something is wrong it returns the
// field and what to do about it.
func added(next *settings.Settings, form Form) (refs map[string]string, field, problem string) {
	refs = map[string]string{}
	list := slices.DeleteFunc(slices.Clone(next.AddedAI), func(a settings.AddedAI) bool { return slices.Contains(form.Remove, a.Key) })
	for i, typed := range form.Added {
		name := fmt.Sprintf("added.%d.", i)
		at := slices.IndexFunc(list, func(a settings.AddedAI) bool { return a.Key == typed.Key })
		if at < 0 && typed.Key != "" {
			// Someone else removed it while this page was open.
			continue
		}
		title := strings.TrimSpace(typed.Title)
		if at < 0 {
			if len(list) >= most {
				return nil, "added", fmt.Sprintf("You can add up to %d services.", most)
			}
			address := strings.TrimRight(strings.TrimSpace(typed.Address), "/")
			address = strings.TrimSuffix(address, "/chat/completions")
			if problem := settings.AIAddressProblem(address); problem != "" {
				return nil, name + "address", problem
			}
			slug := str.Slug(title)
			list = append(list, settings.AddedAI{
				Key: strings.Trim(slug[:min(len(slug), 40)]+"-"+strings.ToLower(rand.Text()[:8]), "-"), Address: address,
			})
			at = len(list) - 1
			if typed.Ref != "" {
				refs[typed.Ref] = list[at].Key
			}
		}
		a := &list[at]
		a.Title, a.Model, a.Photos, a.Service = title, strings.TrimSpace(typed.Model), typed.Photos, typed.Service
		a.NoKey = typed.NoKey && typed.Service.Free
		a.MoreModels = moreModels(*a, typed.MoreModels)
		a.Input, a.Output, a.MonthlyDollars = typed.Input, typed.Output, typed.MonthlyDollars
		if a.Service.Free {
			a.Input, a.Output, a.MonthlyDollars = 0, 0, 0
		}
		switch key := actions.CleanAIKey(typed.APIKey); {
		case typed.ClearKey:
			a.APIKey = ""
		case key != "":
			if problem := actions.AIKeyProblem(a.Key, key); problem != "" {
				return nil, name + "api_key", problem
			}
			a.APIKey = key
		}
		next.AddedAI = list
		same := func(s settings.NamedAI) bool { return s.Key != a.Key && strings.EqualFold(s.Title, title) }
		if slices.ContainsFunc(next.AllAI(), same) {
			return nil, name + "title", "Another service has this name. Choose a different one."
		}
	}
	next.AddedAI = list

	return refs, "", ""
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

// Test names the service to check. Key is one that is typed on the page and not saved yet; without it the saved key is
// tested.
type Test struct {
	Service string `json:"service"`
	Key     string `json:"key"`
}

func (f *Test) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Service, rule.Required), rule.Field(&f.Key, rule.Max(500)))
}

// CheckKey sends one tiny request with a typed key or the site's saved one, also while the service is still off.
func CheckKey(r *web.Request) *web.Response {
	form, err := r.Validate[Test]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	service, found := cfg.FindAI(form.Service)
	if !found {
		return web.Invalid("service", "This service was removed.")
	}
	client, err := services.AIFor(r, func(name string, _ settings.AIService) bool { return name == form.Service })
	if err != nil {
		return web.Fail(err)
	}
	name := service.Title
	typed := actions.CleanAIKey(form.Key)
	if typed != "" {
		if problem := actions.AIKeyProblem(form.Service, typed); problem != "" {
			inertia.Flash(r, "error", problem)
			return web.Back()
		}
		client.SetKey(form.Service, typed)
	}
	if !client.Configured() {
		return web.Invalid(form.Service+"_key", "Save a "+name+" key first, then test it.")
	}
	which := "the saved key"
	if saved := key(&cfg, form.Service); typed != "" {
		which = "the key you typed"
	} else if saved == "" && !settings.SiteWork(form.Service) {
		which = "no key"
	} else if saved == "" {
		which = "the key in the server’s .env file"
	} else {
		which += " (" + hint(saved) + ")"
	}
	if down, all := client.PingAll(r, form.Service); all > 1 && len(down) > 0 && len(down) < all {
		inertia.Flash(r, "error", fmt.Sprintf("%s works with %s, but %d of its %d models did not answer: %s. The others are used instead.",
			name, which, len(down), all, strings.Join(down, "; ")))
		return web.Back()
	}
	took, err := client.Ping(r, nil)
	switch {
	case err == nil && typed != "":
		inertia.Flash(r, "toast", name+" accepts "+which+". Press Save to use it.")
	case err == nil && which == "no key":
		inertia.Flash(r, "toast", name+" works without a key ("+took.Round(100*time.Millisecond).String()+").")
	case err == nil:
		inertia.Flash(r, "toast", name+" works with "+which+" ("+took.Round(100*time.Millisecond).String()+").")
	case ai.Problem(err.Error()) == ai.ProblemKey && which == "no key":
		inertia.Flash(r, "error", name+" does not answer without a key. Add a key, or use only its free models.")
	case ai.Problem(err.Error()) == ai.ProblemKey:
		inertia.Flash(r, "error", name+" does not accept "+which+". It may be deleted or not copied whole. Make a new key on "+name+"’s website, paste it here and test it.")
	default:
		inertia.Flash(r, "error", name+" did not answer: "+err.Error())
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

func key(s *settings.Settings, service string) string {
	if i := slices.IndexFunc(s.AddedAI, func(a settings.AddedAI) bool { return a.Key == service }); i >= 0 {
		return s.AddedAI[i].APIKey
	}

	return *keyBox(s, service)
}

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
		"ai_limits":              s.AILimits,
		"ai_text_only":           s.AITextOnly,
		"groq_models":            s.GroqModels,
		"gemini_models":          s.GeminiModels,
		"claude_model":           s.ClaudeModel,
		"claude_monthly_dollars": s.ClaudeMonthlyDollars,
		"taka_per_dollar":        s.TakaPerDollar,
		"services":               s.AIServices(),
		"added":                  withoutKeys(s.AddedAI),
		"ai_parts":               s.AIParts,
	}
}

func withoutKeys(list []settings.AddedAI) []settings.AddedAI {
	out := []settings.AddedAI{}
	for _, a := range list {
		a.APIKey = ""
		out = append(out, a)
	}

	return out
}

// changes lists what an admin changed for the audit log, never the keys themselves.
func changes(old, next settings.Settings) map[string]any {
	before, after := public(old), public(next)
	was, is := old.AIServices(), next.AIServices()
	for _, name := range settings.AIServiceNames {
		before[name], after[name] = *was.Get(name), *is.Get(name)
	}
	for _, a := range withoutKeys(old.AddedAI) {
		before[a.Key], after[a.Key] = a, "removed"
	}
	for _, a := range withoutKeys(next.AddedAI) {
		after[a.Key] = a
	}
	delete(after, "services")
	delete(after, "added")
	out := map[string]any{}
	for field, value := range after {
		if !reflect.DeepEqual(before[field], value) && fmt.Sprint(before[field]) != fmt.Sprint(value) {
			out[field] = map[string]any{"from": before[field], "to": value}
		}
	}
	for _, service := range next.AllAI() {
		before := ""
		if _, there := old.FindAI(service.Key); there {
			before = key(&old, service.Key)
		}
		if before != key(&next, service.Key) {
			out[service.Key+"_key"] = "changed"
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
