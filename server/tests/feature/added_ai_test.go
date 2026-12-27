package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/settings"
	"app/tests"
)

const openAIURL = "api.openai.com/*"

// chatGPT is a paid service as an admin would add it.
func chatGPT(change func(*settings.AddedAI)) settings.AddedAI {
	a := settings.AddedAI{
		Key: "chatgpt-abc", Title: "ChatGPT", Address: "https://api.openai.com/v1", Model: "gpt-6-luna", Photos: true,
		Input: 0.1, Output: 0.5, MonthlyDollars: 5, APIKey: "sk-site-chatgpt",
		Service: settings.AIService{On: true, KeyURL: "https://platform.openai.com/api-keys", StepsEn: "Make a key.", StepsBn: "কী বানাও।"},
	}
	change(&a)

	return a
}

func chatReply(content string, input, output int) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{
		"choices": []map[string]any{{"message": map[string]string{"content": content}, "finish_reason": "stop"}},
		"usage":   map[string]int{"prompt_tokens": input, "completion_tokens": output, "total_tokens": input + output},
	})
}

func addedForm(change map[string]string) url.Values {
	form := aiServicesForm(map[string]string{
		"added[0][title]": "ChatGPT", "added[0][address]": "https://api.openai.com/v1/", "added[0][model]": "gpt-6-luna",
		"added[0][input]": "0.1", "added[0][output]": "0.5", "added[0][monthly_dollars]": "5", "added[0][api_key]": "sk-proj-secret-gpt",
		"added[0][service][on]": "true", "added[0][service][own_keys]": "true", "added[0][service][students]": "true",
		"added[0][service][key_url]": "https://platform.openai.com/api-keys", "added[0][service][steps_en]": "Make a key.", "added[0][service][steps_bn]": "কী বানাও।",
	})
	for k, v := range change {
		form.Set(k, v)
	}

	return form
}

func TestAnAdminAddsChangesAndRemovesAnAIService(t *testing.T) {
	client := tests.New(t)
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor = false })
	as := client.ActingAs(&admin).From("/admin/ai-services")

	for field, value := range map[string]string{
		"title": "Groq", "model": "GPT 6 Luna", "output": "0", "monthly_dollars": "0", "api_key": "gsk_wrong", "service.steps_bn": "",
		"address": "https://169.254.169.254/v1",
	} {
		name := "added[0][" + strings.ReplaceAll(field, ".", "][") + "]"
		as.Put("/admin/ai-services", addedForm(map[string]string{name: value})).AssertRedirectBackWithErrors("added.0." + field)
	}
	for _, address := range []string{"http://api.openai.com/v1", "https://localhost/v1", "https://db.internal/v1", "https://a:b@api.openai.com/v1", "ChatGPT"} {
		as.Put("/admin/ai-services", addedForm(map[string]string{"added[0][address]": address})).AssertRedirectBackWithErrors("added.0.address")
	}

	// A refused form must not leave its keys in the session.
	as.Put("/admin/ai-services", addedForm(map[string]string{"added[0][title]": "", "groq_key": "gsk_typed"})).
		AssertRedirectBackWithErrors("added.0.title").AssertSessionMissing("_old_input.added").AssertSessionMissing("_old_input.groq_key")

	as.Put("/admin/ai-services", addedForm(nil)).AssertRedirectBackWithoutErrors()
	saved, err := settings.Get(client.Context())
	if err != nil || len(saved.AddedAI) != 1 {
		t.Fatalf("got %+v (%v)", saved.AddedAI, err)
	}
	gpt := saved.AddedAI[0]
	if !strings.HasPrefix(gpt.Key, "chatgpt-") || gpt.Address != "https://api.openai.com/v1" || gpt.APIKey != "sk-proj-secret-gpt" || !gpt.Service.Students {
		t.Fatalf("got %+v", gpt)
	}
	as.Get("/admin/ai-services").AssertOK().AssertProp("settings.added.0.title", "ChatGPT").AssertProp("secrets."+gpt.Key, "••••-gpt").AssertDontSee("sk-proj-secret-gpt")

	// The test button uses the saved key, and the address and the key stay when the service is changed.
	fake := httpclienttest.New(client).Respond(openAIURL, chatReply(`{"ok":true}`, 10, 5))
	as.Post("/admin/ai-services/test", url.Values{"service": {gpt.Key}}).AssertRedirectBackWithoutErrors()
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return r.URL == "https://api.openai.com/v1/chat/completions" && r.HasHeader("Authorization", "Bearer sk-proj-secret-gpt")
	})
	as.Put("/admin/ai-services", addedForm(map[string]string{
		"added[0][key]": gpt.Key, "added[0][address]": "https://evil.example.com", "added[0][api_key]": "", "added[0][title]": "ChatGPT Luna", "added[0][service][free]": "true",
	})).AssertRedirectBackWithoutErrors()
	saved, _ = settings.Get(client.Context())
	if a := saved.AddedAI; len(a) != 1 || a[0].Address != gpt.Address || a[0].APIKey != gpt.APIKey || a[0].Title != "ChatGPT Luna" || a[0].Input != 0 {
		t.Fatalf("got %+v", a)
	}

	// A page that was opened before the service was added does not remove it.
	as.Put("/admin/ai-services", aiServicesForm(nil)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).From("/profile").Put("/profile/ai-keys", url.Values{"service": {gpt.Key}, "key": {"sk-proj-mine"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("added_ai_keys", db.Values{"service": gpt.Key})
	as = client.ActingAs(&admin).From("/admin/ai-services")
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"remove[0]": gpt.Key})).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("added_ai_keys", db.Values{"service": gpt.Key})
	if saved, _ = settings.Get(client.Context()); len(saved.AddedAI) != 0 {
		t.Fatalf("got %+v", saved.AddedAI)
	}
	audit, err := db.Select[string](client.Context(), "select coalesce(cast(changes as text), '') from audit_logs where action = 'settings.ai_updated'")
	if all := strings.Join(audit, "\n"); err != nil || strings.Contains(all, "secret") || !strings.Contains(all, "removed") {
		t.Fatalf("got %v (%v)", audit, err)
	}
}

func TestTheTutorAnswersWithAnAddedServiceUntilItsLimit(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	setAIServices(t, client, func(s *settings.Settings) {
		s.GroqKey = "gsk_site"
		s.AI.Groq.Students = true
		s.AddedAI = []settings.AddedAI{chatGPT(func(a *settings.AddedAI) { a.Service.Students, a.MonthlyDollars = true, 1 })}
	})
	fake := httpclienttest.New(client).
		Respond(openAIURL, chatReply("Ice floats.", 2000, 1000)).
		Respond("api.groq.com/*", groqReply("From Groq."))
	as := client.ActingAs(&student).From("/tutor")
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	ask := fmt.Sprintf("/tutor/chats/%s/messages", latestTutorChat(t, client, student.ID).UUID)
	as.Post(ask, url.Values{"message": {"Why does ice float?"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "role": "assistant", "content": "Ice floats."})
	client.AssertDatabaseHas("ai_requests", db.Values{"provider": "chatgpt-abc", "model": "gpt-6-luna", "tokens": 3000, "micros": 700})
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		_, temperature := r.Data()["temperature"]
		return r.Data()["model"] == "gpt-6-luna" && r.Data()["max_completion_tokens"] != nil && !temperature
	})

	row := models.AIRequest{Purpose: "tutor", Provider: "chatgpt-abc", Model: "gpt-6-luna", OK: true, Tokens: 9, Micros: 1_000_000}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	as.Post(ask, url.Values{"message": {"And oil?"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "role": "assistant", "content": "From Groq."})
	if n := sentTo(fake, "openai.com"); n != 1 {
		t.Fatalf("want 1 request to ChatGPT, got %d", n)
	}
	if used, err := ai.MonthTokens(client.Context()); err != nil || used != 0 {
		t.Fatalf("got %d tokens (%v)", used, err)
	}
}

func TestAnAddedServiceIsOnlyForThePeopleAnAdminChose(t *testing.T) {
	client := tests.New(t)
	student, reviewer := client.Create(factories.Student), client.Create(factories.Staff(models.Reviewer))
	setAIServices(t, client, func(s *settings.Settings) {
		s.GroqKey = "gsk_site"
		s.AI.Groq.Students = true
		s.AddedAI = []settings.AddedAI{chatGPT(func(a *settings.AddedAI) { a.Service.Teachers = true })}
	})
	site, err := services.AI(client.Context())
	if err != nil || site.Added[0].Key != "" || site.GroqKey == "" {
		t.Fatalf("the site's own work must not use it: %+v (%v)", site, err)
	}
	access, _, err := actions.StudentAI(client.Context(), student.ID)
	if err != nil || access.Client.Added[0].Key != "" {
		t.Fatalf("got %+v (%v)", access.Client, err)
	}
	staff, err := actions.StaffAI(client.Context(), &reviewer.ID)
	if err != nil || staff.Added[0].Key != "sk-site-chatgpt" {
		t.Fatalf("got %+v (%v)", staff, err)
	}
}

func TestAStudentAddsAKeyForAnAddedService(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	own := func(on bool) {
		setAIServices(t, client, func(s *settings.Settings) {
			s.AddedAI = []settings.AddedAI{chatGPT(func(a *settings.AddedAI) { a.Service.On, a.Service.OwnKeys, a.Input = on, true, 1000 })}
		})
	}
	own(true)
	as := client.ActingAs(&student).From("/profile")
	as.Get("/profile").AssertOK().AssertProp("keyServices.1.key", "chatgpt-abc").AssertProp("keyServices.1.name", "ChatGPT").AssertDontSee("sk-site-chatgpt")
	save := func(service, key string) url.Values { return url.Values{"service": {service}, "key": {key}} }
	as.Put("/profile/ai-keys", save("chatgpt-abc", "gsk_wrong")).AssertRedirectBackWithErrors("chatgpt-abc_key")
	as.Put("/profile/ai-keys", save("chatgpt-abc", "")).AssertRedirectBackWithErrors("chatgpt-abc_key")
	as.Put("/profile/ai-keys", save("nothing", "sk-proj-mine1234")).AssertRedirectBackWithErrors("nothing_key")
	as.Put("/profile/ai-keys", save("chatgpt-abc", "sk-proj-first")).AssertRedirectBackWithoutErrors()
	as.Put("/profile/ai-keys", save("chatgpt-abc", "sk-proj-mine1234")).AssertRedirectBackWithoutErrors()
	as.Get("/profile").AssertProp("aiKeys.chatgpt-abc", "…1234").AssertProp("aiState", "on").AssertDontSee("sk-proj-mine1234")

	fake := httpclienttest.New(client).Respond(openAIURL, chatReply(`{"ok":true}`, 10, 5))
	as.Post("/profile/ai-keys/test", url.Values{"service": {"chatgpt-abc"}}).AssertRedirectBackWithoutErrors()
	fake.AssertSent(func(r *httpclienttest.Request) bool { return r.HasHeader("Authorization", "Bearer sk-proj-mine1234") })
	client.AssertDatabaseHas("ai_requests", db.Values{"provider": "chatgpt-abc", "purpose": "key_test_own_key", "ok": true, "tokens": 0, "micros": 0})

	own(false)
	as.Get("/profile").AssertProp("aiState", "needs_key").AssertProp("aiNames.chatgpt-abc", "ChatGPT").AssertProp("aiKeys.chatgpt-abc", "…1234")
	as.Delete("/profile/ai-keys/chatgpt-abc").AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("added_ai_keys", db.Values{"user_id": student.ID})
	as.Delete("/profile/ai-keys/chatgpt-abc").AssertNotFound()
}

func TestAnAddedServiceCopesWithWhatCompaniesDoDifferently(t *testing.T) {
	ask := func(t *testing.T, a ai.Added, req ai.Request, answers ...httpclienttest.Answer) (string, *httpclienttest.Fake, *laraveltest.Client, error) {
		client := tests.New(t)
		a.Provider, a.Address, a.Key, a.Model, a.MonthlyDollars = "other", "https://ai.example.com/v1", "key", "m", 5
		fake := httpclienttest.New(client).Respond("ai.example.com/*", httpclienttest.NewSequence(answers...))
		req.Purpose, req.System, req.Prompt = "tutor", "ssssssssss", "pppppppppp"
		got, err := (&ai.Client{Added: []ai.Added{a}}).JSON(client.Context(), req, nil)
		return got, fake, client, err
	}
	bad := func(status int, code, message string) httpclienttest.Response {
		return httpclienttest.JSON(map[string]any{"error": map[string]any{"code": code, "message": message}}).WithStatus(status)
	}

	t.Run("options it refuses", func(t *testing.T) {
		got, fake, _, err := ask(t, ai.Added{}, ai.Request{}, bad(400, "", "unknown field response_format"), chatReply(`{"a":1}`, 1, 1))
		if err != nil || got != `{"a":1}` || len(fake.Sent()) != 2 || fake.Sent()[1].Data()["response_format"] != nil {
			t.Fatalf("got %q (%v)", got, err)
		}
	})
	t.Run("a stream with its price at the end", func(t *testing.T) {
		stream := "data: {\"choices\":[{\"delta\":{\"content\":\"Hello \"}}],\"usage\":null}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"you\"}}]}\n\n" +
			"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":100,\"completion_tokens\":10,\"total_tokens\":110}}\n\ndata: [DONE]\n\n"
		var pieces []string
		got, _, client, err := ask(t, ai.Added{Input: 1, Output: 2}, ai.Request{Text: true, OnText: func(p string) { pieces = append(pieces, p) }},
			httpclienttest.Text(stream).WithHeader("Content-Type", "text/event-stream"))
		if err != nil || got != "Hello you" || len(pieces) != 2 {
			t.Fatalf("got %q in %q (%v)", got, pieces, err)
		}
		client.AssertDatabaseHas("ai_requests", db.Values{"provider": "other", "tokens": 110, "micros": 120})
	})
	t.Run("no word about what it used", func(t *testing.T) {
		_, _, client, err := ask(t, ai.Added{Input: 1, Output: 2}, ai.Request{Text: true}, groqReply("aaaaaaaaaa"))
		if err != nil {
			t.Fatal(err)
		}
		client.AssertDatabaseHas("ai_requests", db.Values{"provider": "other", "tokens": 15, "micros": 20})
	})
	for name, answer := range map[string]httpclienttest.Response{
		ai.ProblemCredit: bad(429, "insufficient_quota", "You exceeded your current quota"),
		ai.ProblemLimit:  bad(429, "rate_limit_exceeded", "Slow down"),
		ai.ProblemKey:    bad(401, "invalid_api_key", "Incorrect API key"),
		ai.ProblemOther:  httpclienttest.Text("").WithStatus(302),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, _, err := ask(t, ai.Added{}, ai.Request{Text: true}, answer); err == nil || ai.Problem(err.Error()) != name {
				t.Fatalf("got %v", err)
			}
		})
	}
}
