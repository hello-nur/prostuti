// Package aikeytests checks that the student's saved Groq key works, with one tiny request.
package aikeytests

import (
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
	if key.Groq() == "" {
		return web.Invalid("groq_key", "Save your Groq key first, then test it.")
	}
	site, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	client := ai.Client{GroqKey: key.Groq(), GroqModels: site.GroqModels, OwnKey: true}
	started := time.Now()
	_, err = client.JSON(r, ai.Request{
		Purpose: "key_test", UserID: &models.CurrentUser(r).ID,
		System: "You check that an API key works.", Prompt: `Reply with the JSON {"ok": true}.`,
		Timeout: 20 * time.Second,
	}, nil)
	if err != nil {
		inertia.Flash(r, "error", "Groq: "+lang.Text(r, ai.Reason(err)))
	} else {
		took := time.Since(started).Round(100 * time.Millisecond).String()
		inertia.Flash(r, "toast", "Groq: "+lang.Text(r, "working")+" ("+took+")")
	}

	return web.Back()
}
