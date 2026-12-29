package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/settings"
	"app/tests"
)

// kilo is a free added service with models to fall back on.
func kilo(change func(*settings.AddedAI)) settings.AddedAI {
	a := settings.AddedAI{
		Key: "kilo-abc", Title: "Kilo", Address: "https://ai-gateway.kilo.ai/api/v1", Model: "kilo-auto/free", APIKey: "kilo_pat_site",
		Service: settings.AIService{On: true, Free: true},
	}
	change(&a)

	return a
}

// modelsAsked lists the models that were asked, in order.
func modelsAsked(fake *httpclienttest.Fake) []string {
	list := []string{}
	for _, r := range fake.Sent() {
		if m, ok := r.Data()["model"].(string); ok {
			list = append(list, m)
		}
	}

	return list
}

func TestAnAdminChoosesWhichAIDoesEachPart(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	setAIServices(t, client, func(s *settings.Settings) {
		s.AddedAI = []settings.AddedAI{kilo(func(*settings.AddedAI) {})}
	})
	as := client.ActingAs(&admin).From("/admin/ai-services")
	parts := func() map[string][]string {
		t.Helper()
		saved, err := settings.Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return saved.AIParts
	}

	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"ai_parts[everything][0]": "groq"})).AssertRedirectBackWithErrors("ai_parts.everything")
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{
		"ai_parts[tutor][0]": "kilo-abc", "ai_parts[tutor][1]": "groq", "ai_parts[tutor][2]": "gemini",
	})).AssertRedirectBackWithErrors("ai_parts.tutor")

	as.Put("/admin/ai-services", aiServicesForm(map[string]string{
		"ai_parts[tutor][0]": "kilo-abc", "ai_parts[tutor][1]": "groq", "ai_parts[lessons][0]": "gone-service",
	})).AssertRedirectBackWithoutErrors()
	if got := parts(); len(got) != 1 || !slices.Equal(got["tutor"], []string{"kilo-abc", "groq"}) {
		t.Fatalf("got %v", got)
	}
	as.Get("/admin/ai-services").AssertOK().AssertProp("settings.ai_parts.tutor.0", "kilo-abc")

	// A page from before there was a choice changes nothing, and a removed service leaves the choice.
	as.Put("/admin/ai-services", aiServicesForm(nil)).AssertRedirectBackWithoutErrors()
	if got := parts(); len(got["tutor"]) != 2 {
		t.Fatalf("got %v", got)
	}
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"remove[0]": "kilo-abc"})).AssertRedirectBackWithoutErrors()
	if got := parts(); !slices.Equal(got["tutor"], []string{"groq"}) {
		t.Fatalf("got %v", got)
	}
}

func TestAServiceIsAddedAndChosenInOneSave(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor = false })
	as := client.ActingAs(&admin).From("/admin/ai-services")

	as.Put("/admin/ai-services", addedForm(map[string]string{
		"added[0][ref]": "new-1", "ai_parts[fix-second][0]": "new-1", "ai_parts[fix-second][1]": "groq", "ai_parts[explain][0]": "new-2",
	})).AssertRedirectBackWithoutErrors()
	saved, err := settings.Get(client.Context())
	if err != nil || len(saved.AddedAI) != 1 {
		t.Fatalf("got %v, %v", saved.AddedAI, err)
	}
	if got := saved.AIParts; len(got) != 1 || !slices.Equal(got["fix-second"], []string{saved.AddedAI[0].Key, "groq"}) {
		t.Fatalf("got %v", got)
	}
}

func TestOnlyAFreeServiceKeepsMoreModels(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor = false })
	as := client.ActingAs(&admin).From("/admin/ai-services")
	more := map[string]string{"added[0][more_models][0]": "gpt-6-luna", "added[0][more_models][1]": "other/free", "added[0][more_models][2]": "other/free"}

	wrong := addedForm(more)
	wrong.Set("added[0][more_models][1]", "Other Free")
	as.Put("/admin/ai-services", wrong).AssertRedirectBackWithErrors("added.0.more_models.1")

	as.Put("/admin/ai-services", addedForm(more)).AssertRedirectBackWithoutErrors()
	saved, err := settings.Get(client.Context())
	if err != nil || len(saved.AddedAI[0].MoreModels) != 0 {
		t.Fatalf("a paid service has prices for one model only, got %v (%v)", saved.AddedAI[0].MoreModels, err)
	}
	more["added[0][key]"], more["added[0][service][free]"] = saved.AddedAI[0].Key, "true"
	as.Put("/admin/ai-services", addedForm(more)).AssertRedirectBackWithoutErrors()
	if saved, _ = settings.Get(client.Context()); !slices.Equal(saved.AddedAI[0].MoreModels, []string{"other/free"}) {
		t.Fatalf("got %v", saved.AddedAI[0].MoreModels)
	}

	// The test asks every model and names the one that is gone.
	httpclienttest.New(client).Respond(openAIURL, httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		if r.Data()["model"] == "other/free" {
			return httpclienttest.Status(http.StatusNotFound)
		}
		return chatReply(`{"ok":true}`, 10, 5)
	}))
	as.Post("/admin/ai-services/test", url.Values{"service": {saved.AddedAI[0].Key}}).AssertRedirectBackWithoutErrors().
		AssertFlash("error", "ChatGPT works with the saved key (••••-gpt), but 1 of its 2 models did not answer: other/free (status 404). The others are used instead.")
}

func TestAPartAsksTheChosenServiceAndItsMoreModels(t *testing.T) {
	client := tests.New(t)
	student, other := client.Create(factories.Student), client.Create(factories.Student)
	tutor := func(services ...string) {
		t.Helper()
		setAIServices(t, client, func(s *settings.Settings) {
			s.GroqKey = "gsk_site"
			s.AI.Groq.Students = true
			s.AddedAI = []settings.AddedAI{kilo(func(a *settings.AddedAI) {
				a.MoreModels = []string{"second/free", "third/free"}
				a.Service.People = []int64{student.ID}
			})}
			s.AIParts = map[string][]string{ai.PartTutor: services, ai.PartIELTS: {"groq"}}
		})
	}
	tutor("kilo-abc")
	answers := map[string]httpclienttest.Answer{
		"kilo-auto/free": httpclienttest.Status(http.StatusTooManyRequests), "second/free": httpclienttest.Status(http.StatusNotFound),
		"third/free": chatReply("From Kilo.", 10, 5),
	}
	fake := httpclienttest.New(client).
		Respond("ai-gateway.kilo.ai/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
			return answers[r.Data()["model"].(string)]
		})).
		Respond("api.groq.com/*", groqReply("From Groq."))
	ask := func(user models.User, purpose string) (string, error) {
		t.Helper()
		access, _, err := actions.StudentAI(client.Context(), user.ID)
		if err != nil {
			t.Fatal(err)
		}
		return access.Client.JSON(client.Context(), ai.Request{Purpose: purpose, UserID: &user.ID, Prompt: "Hello", Text: true}, nil)
	}

	if text, err := ask(student, "tutor"); err != nil || text != "From Kilo." {
		t.Fatalf("got %q (%v)", text, err)
	}
	if got := modelsAsked(fake); !slices.Equal(got, []string{"kilo-auto/free", "second/free", "third/free"}) {
		t.Fatalf("asked %v", got)
	}
	if text, err := ask(student, "ielts-writing"); err != nil || text != "From Groq." {
		t.Fatalf("got %q (%v)", text, err)
	}
	// The choice gives nobody a service they may not use.
	if text, err := ask(other, "tutor"); err != nil || text != "From Groq." {
		t.Fatalf("got %q (%v)", text, err)
	}

	// A choice of one service is kept to when it fails. With a second one, that one answers.
	answers["third/free"] = httpclienttest.Status(http.StatusInternalServerError)
	groq := sentTo(fake, "groq.com")
	if _, err := ask(student, "tutor"); err == nil || sentTo(fake, "groq.com") != groq {
		t.Fatalf("want no answer and nothing sent to Groq, got %v", err)
	}
	tutor("kilo-abc", "groq")
	if text, err := ask(student, "tutor"); err != nil || text != "From Groq." {
		t.Fatalf("got %q (%v)", text, err)
	}
}

func TestTheSitesOwnWorkUsesAnAddedServiceOnlyWhereItIsChosen(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	setAIServices(t, client, func(s *settings.Settings) {
		s.GroqKey = "gsk_site"
		s.Pool.DailyTokens = 1000
		s.AI.Claude.On = true
		s.AddedAI = []settings.AddedAI{kilo(func(*settings.AddedAI) {})}
		s.AIParts = map[string][]string{ai.PartPacks: {"kilo-abc"}, ai.PartFixSecond: {"kilo-abc"}, ai.PartTutor: {"claude"}, ai.PartSets: {"claude"}}
	})
	fake := httpclienttest.New(client).
		Respond("ai-gateway.kilo.ai/*", chatReply(`{"results":[{"i":0,"correct":1,"reason":"কারণ"}]}`, 10, 5)).
		Respond("api.groq.com/*", groqReply(`{"results":[{"i":0,"correct":1,"reason":"কারণ"}]}`))
	site, err := services.AI(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	question := []ai.QuestionText{{Stem: "২ + ২ = ?", Options: []string{"৩", "৪", "৫", "৬"}}}
	went := func(host string, ask func() error) {
		t.Helper()
		before := sentTo(fake, host)
		if err := ask(); err != nil || sentTo(fake, host) != before+1 {
			t.Fatalf("want one request to %s, got %d (%v)", host, sentTo(fake, host)-before, err)
		}
	}
	went("kilo.ai", func() error { _, err := site.SolveMCQs(client.Context(), "Math", "SSC", "1", question); return err })
	went("groq.com", func() error { _, err := site.ExplainMCQs(client.Context(), "Math", "SSC", "1", question); return err })
	went("groq.com", func() error {
		_, by, err := site.FirstAnswer(client.Context(), false, "Math", "SSC", "1", question)
		if by != "openai" {
			t.Errorf("got %q", by)
		}
		return err
	})
	went("kilo.ai", func() error {
		_, other, err := site.SecondOpinion(client.Context(), "groq", "Math", "SSC", "1", question)
		if !other {
			t.Error("want another AI")
		}
		return err
	})

	// Staff who may not use Claude do not get it through a choice made for what people ask themselves.
	staff, err := actions.StaffAI(client.Context(), &reviewer.ID)
	if err != nil || staff.ClaudeKey != "" || !staff.Can(ai.PartSets) {
		t.Fatalf("got %+v (%v)", staff, err)
	}

	// Groq's full day and the pools' share of it stop only the work Groq does.
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.AIRequest{Purpose: ai.PoolWrite, Provider: "groq", Model: "m", OK: true, Tokens: 5000}); err != nil {
		t.Fatal(err)
	}
	if err := actions.PartTurn(client.Context(), site, cfg.Pool, ai.PartPacks); err != nil {
		t.Fatal(err)
	}
	if err := actions.PartTurn(client.Context(), site, cfg.Pool, ai.PartExplain); err != actions.ErrPoolDay {
		t.Fatalf("got %v", err)
	}
	// What the other service used does not count as Groq's.
	if _, err := db.Table("ai_requests").Update(client.Context(), db.Values{"provider": "kilo-abc"}); err != nil {
		t.Fatal(err)
	}
	if spent, err := actions.PoolDaySpent(client.Context(), cfg.Pool); err != nil || spent {
		t.Fatalf("got %v (%v)", spent, err)
	}
}
