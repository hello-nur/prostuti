// Package aikeytests checks that one of the student's saved keys works, with one tiny request.
package aikeytests

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/lang"
	"app/models"
	"app/services"
	"app/settings"
)

// Test names the service to check; without one it is Groq, which was the only service before.
type Test struct {
	Service string `json:"service"`
}

func (f *Test) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Service, rule.Max(60)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Test]()
	if err != nil {
		return web.Fail(err)
	}
	service := form.Service
	if service == "" {
		service = settings.Groq
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	about, found := cfg.FindAI(service)
	if !found {
		return web.Invalid("service", "This AI service is not in use right now.")
	}
	user := models.CurrentUser(r)
	keys, err := actions.StudentAIKey(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if keys.Get(service) == "" {
		return web.Invalid(service+"_key", "Save your key first, then test it.")
	}
	client, err := services.AIFor(r, func(string, settings.AIService) bool { return false })
	if err != nil {
		return web.Fail(err)
	}
	client.SetKey(service, keys.Get(service))
	client.Own = map[string]bool{service: true}

	name := about.Title + ": "
	took, err := client.Ping(r, &user.ID)
	if err != nil {
		inertia.Flash(r, "error", name+lang.Text(r, ai.Reason(err)))
	} else {
		inertia.Flash(r, "toast", name+lang.Text(r, "working")+" ("+took.Round(100*time.Millisecond).String()+")")
	}

	return web.Back()
}
