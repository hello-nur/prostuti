// Package aikeytests checks that the student's saved Groq and Gemini keys work, with one tiny request to each.
package aikeytests

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/lang"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	key, err := actions.StudentAIKey(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if key.Groq() == "" && key.Gemini() == "" {
		return web.Invalid("groq_key", "Save a Groq or Gemini key first, then test it.")
	}
	site, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	var lines []string
	failed := false
	try := func(name string, client ai.Client) {
		client.OwnKey = true
		started := time.Now()
		_, err := client.JSON(r, ai.Request{
			Purpose: "key_test", UserID: &models.CurrentUser(r).ID,
			System: "You check that an API key works.", Prompt: `Reply with the JSON {"ok": true}.`,
			Timeout: 20 * time.Second,
		}, nil)
		if err != nil {
			failed = true
			lines = append(lines, name+": "+lang.Text(r, reason(err)))
			return
		}
		lines = append(lines, name+": "+lang.Text(r, "working")+" ("+time.Since(started).Round(100*time.Millisecond).String()+")")
	}
	if key.Groq() != "" {
		try("Groq", ai.Client{GroqKey: key.Groq(), GroqModels: site.GroqModels})
	}
	if key.Gemini() != "" {
		try("Gemini", ai.Client{GeminiKey: key.Gemini(), GeminiModels: site.GeminiModels})
	}

	result := strings.Join(lines, " · ")
	if failed {
		inertia.Flash(r, "error", result)
	} else {
		inertia.Flash(r, "toast", result)
	}

	return web.Back()
}

// reason turns a provider's error into words a student can act on.
func reason(err error) string {
	msg := strings.ToLower(err.Error())
	var limited *ai.RateLimited
	switch {
	case strings.Contains(msg, "status 401"), strings.Contains(msg, "status 403"),
		strings.Contains(msg, "invalid api key"), strings.Contains(msg, "api key not valid"), strings.Contains(msg, "api_key_invalid"):
		return "the key is not valid. Copy it again from the website and save it"
	case errors.As(err, &limited), strings.Contains(msg, "status 429"):
		return "the free limit is used up for now. Try again in a minute"
	default:
		return "could not reach the service. Try again in a minute"
	}
}
