package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/settings"
	"app/tests"
)

const claudeURL = "api.anthropic.com/*"

// claudeReply is a streamed answer from the Claude API, with what it read and wrote in tokens.
func claudeReply(text string, input, output int, stop string) httpclienttest.Response {
	piece, _ := json.Marshal(text)
	events := []string{
		fmt.Sprintf(`{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":%d,"output_tokens":1}}}`, input),
		`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":` + string(piece) + `}}`,
		`{"type":"content_block_stop","index":0}`,
		fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q,"stop_sequence":null},"usage":{"output_tokens":%d}}`, stop, output),
		`{"type":"message_stop"}`,
	}
	var body strings.Builder
	for _, e := range events {
		var kind struct{ Type string }
		_ = json.Unmarshal([]byte(e), &kind)
		body.WriteString("event: " + kind.Type + "\ndata: " + e + "\n\n")
	}

	return httpclienttest.Text(body.String()).WithHeader("Content-Type", "text/event-stream")
}

// setAIServices saves the services after change, starting from the defaults with a key for Claude.
func setAIServices(t *testing.T, client interface{ Context() context.Context }, change func(*settings.Settings)) {
	t.Helper()
	changeSettings(t, client, func(s *settings.Settings) {
		s.StaffTwoFactor = false
		all := settings.DefaultAIServices()
		s.AI = &all
		s.ClaudeKey = "sk-ant-site"
		change(s)
	})
}

func sentTo(fake *httpclienttest.Fake, host string) int {
	n := 0
	for _, r := range fake.Sent() {
		if strings.Contains(r.URL, host) {
			n++
		}
	}

	return n
}

func aiServicesForm(change map[string]string) url.Values {
	form := url.Values{
		"student_ai": {"true"}, "ai_practice_per_day": {"5"}, "tutor_per_day": {"30"}, "ai_monthly_tokens": {"0"},
		"claude_model": {"claude-haiku-5-5"}, "claude_monthly_dollars": {"5"}, "taka_per_dollar": {"125"},
		"services[groq][on]": {"true"}, "services[groq][free]": {"true"}, "services[groq][own_keys]": {"true"},
		"services[groq][key_url]": {"https://console.groq.com/keys"}, "services[groq][steps_en]": {"Copy the key."}, "services[groq][steps_bn]": {"কী কপি করো।"},
		"services[gemini][on]": {"true"}, "services[gemini][free]": {"true"},
	}
	for k, v := range change {
		form.Set(k, v)
	}

	return form
}

func TestClaudeAnswersOnlyThePeopleAnAdminChose(t *testing.T) {
	client := tests.New(t)
	student, named := client.Create(factories.Student), client.Create(factories.Student)
	teacher := client.Create(factories.Staff(models.Teacher))
	ctx := client.Context()
	who := func(change func(*settings.AIService)) map[string]bool {
		setAIServices(t, client, func(s *settings.Settings) {
			s.AI.Claude.On = true
			change(&s.AI.Claude)
		})
		got := map[string]bool{}
		for name, id := range map[string]int64{"student": student.ID, "named": named.ID, "teacher": teacher.ID} {
			access, _, err := actions.StudentAI(ctx, id)
			got[name] = err == nil && access.Client.ClaudeKey == "sk-ant-site" && !access.OwnKey
		}
		return got
	}

	for _, c := range []struct {
		name   string
		change func(*settings.AIService)
		want   string
	}{
		{"nobody", func(*settings.AIService) {}, "map[named:false student:false teacher:false]"},
		{"students", func(s *settings.AIService) { s.Students = true }, "map[named:true student:true teacher:false]"},
		{"teachers", func(s *settings.AIService) { s.Teachers = true }, "map[named:false student:false teacher:true]"},
		{"one person", func(s *settings.AIService) { s.People = []int64{named.ID} }, "map[named:true student:false teacher:false]"},
		{"off", func(s *settings.AIService) { s.On, s.Students, s.Teachers = false, true, true }, "map[named:false student:false teacher:false]"},
	} {
		if got := fmt.Sprint(who(c.change)); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestTheTutorAnswersWithClaudeAndCountsWhatItCosts(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	setAIServices(t, client, func(s *settings.Settings) {
		s.GroqKey = "gsk_site"
		s.AI.Claude.On, s.AI.Claude.People, s.AI.Claude.PerDay = true, []int64{student.ID}, 2
		s.AI.Groq.Students = true
	})
	fake := httpclienttest.New(client).
		Respond(claudeURL, claudeReply("Ice floats.", 2000, 1000, "end_turn")).
		Respond("api.groq.com/*", groqReply("From Groq."))
	as := client.ActingAs(&student).From("/tutor")
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	ask := fmt.Sprintf("/tutor/chats/%s/messages", latestTutorChat(t, client, student.ID).UUID)

	as.Post(ask, url.Values{"message": {"Why does ice float?"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "role": "assistant", "content": "Ice floats."})
	// 2,000 tokens at $0.10 and 1,000 at $0.50 a million.
	client.AssertDatabaseHas("ai_requests", db.Values{"provider": "claude", "model": "claude-haiku-5-5", "purpose": "tutor", "tokens": 3000, "micros": 700})
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := r.Data()
		output, _ := body["output_config"].(map[string]any)
		_, temperature := body["temperature"]
		return r.HasHeader("Authorization", "Bearer sk-ant-site") && body["model"] == "claude-haiku-5-5" && output["effort"] != nil && !temperature && body["fallbacks"] == nil
	})

	// The earlier turns go along, and after the person's daily limit Groq takes over.
	as.Post(ask, url.Values{"message": {"And salt water?"}}).AssertRedirectBackWithoutErrors()
	as.Post(ask, url.Values{"message": {"And oil?"}}).AssertRedirectBackWithoutErrors()
	if n := sentTo(fake, "anthropic"); n != 2 {
		t.Fatalf("want 2 requests to Claude, got %d", n)
	}
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "role": "assistant", "content": "From Groq."})
}

func TestClaudeStopsAtItsMonthlyLimit(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	limit := func(dollars float64) {
		setAIServices(t, client, func(s *settings.Settings) {
			s.ClaudeMonthlyDollars = dollars
			s.AI.Claude.On, s.AI.Claude.Students = true, true
			s.AI.Groq.OwnKeys = false
		})
	}
	limit(5)
	row := models.AIRequest{UserID: &student.ID, Purpose: "tutor", Provider: "claude", Model: "claude-haiku-5-5", OK: true, Tokens: 9, Micros: 5_000_000}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	fake := httpclienttest.New(client).Respond(claudeURL, claudeReply("Hi.", 1, 1, "end_turn"))
	as := client.ActingAs(&student)
	// No service takes students' own keys, so there is nothing for the student to do.
	as.Get("/tutor").AssertOK().AssertProp("aiState", "off")
	if access, _, err := actions.StudentAI(client.Context(), student.ID); err == nil {
		t.Fatalf("want no AI over the limit, got %+v", access)
	}
	fake.AssertNothingSent()
	limit(6)
	as.Get("/tutor").AssertOK().AssertProp("aiState", "on")
	// Claude's tokens have a price of their own and do not use up the token budget of the free services.
	if used, err := ai.MonthTokens(client.Context()); err != nil || used != 0 {
		t.Fatalf("got %d tokens (%v)", used, err)
	}
}

func TestTheSitesOwnWorkNeverUsesClaude(t *testing.T) {
	client := tests.New(t)
	chosen, other := client.Create(factories.Staff(models.Reviewer)), client.Create(factories.Staff(models.Reviewer))
	setAIServices(t, client, func(s *settings.Settings) {
		s.GroqKey = "gsk_site"
		s.AI.Claude.On, s.AI.Claude.Students, s.AI.Claude.People = true, true, []int64{chosen.ID}
	})
	site, err := services.AI(client.Context())
	if err != nil || site.ClaudeKey != "" || site.GroqKey != "gsk_site" {
		t.Fatalf("got %+v (%v)", site, err)
	}
	for _, c := range []struct {
		user *int64
		want string
	}{{&chosen.ID, "sk-ant-site"}, {&other.ID, ""}, {nil, ""}} {
		staff, err := actions.StaffAI(client.Context(), c.user)
		if err != nil || staff.ClaudeKey != c.want || staff.GroqKey != "gsk_site" {
			t.Fatalf("got %+v (%v), want Claude's key %q", staff, err, c.want)
		}
	}
}

func TestAStudentAddsAKeyForAnyServiceThatIsOn(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	setAIServices(t, client, func(s *settings.Settings) {
		s.AI.Claude.On, s.AI.Claude.OwnKeys, s.AI.Claude.StepsEn = true, true, "Buy credit first."
	})
	as := client.ActingAs(&student).From("/profile")
	as.Get("/profile").AssertOK().AssertProp("keyServices.0.key", "groq").AssertProp("keyServices.0.free", true).
		AssertProp("keyServices.1.key", "claude").AssertProp("keyServices.1.free", false).AssertProp("keyServices.1.steps_en", "Buy credit first.").
		AssertPropMissing("keyServices.2").AssertDontSee("sk-ant-site")

	as.Put("/profile/ai-keys", url.Values{"gemini_key": {"AIzaSyA-long-enough-gemini-key"}}).AssertRedirectBackWithErrors("gemini_key")
	as.Put("/profile/ai-keys", url.Values{"claude_key": {"gsk_wrong"}}).AssertRedirectBackWithErrors("claude_key")
	as.Put("/profile/ai-keys", url.Values{"claude_key": {"sk-ant-oat01-plan"}}).AssertRedirectBackWithErrors("claude_key")
	as.Put("/profile/ai-keys", url.Values{"claude_key": {"sk-ant-mine9876"}}).AssertRedirectBackWithoutErrors()
	as.Get("/profile").AssertProp("aiKeys.claude", "…9876").AssertProp("aiState", "on").AssertDontSee("sk-ant-mine9876")

	fake := httpclienttest.New(client).Respond(claudeURL, claudeReply(`{"ok":true}`, 10, 5, "end_turn"))
	as.Post("/profile/ai-keys/test", url.Values{"service": {"claude"}}).AssertRedirectBackWithoutErrors()
	fake.AssertSent(func(r *httpclienttest.Request) bool { return r.HasHeader("Authorization", "Bearer sk-ant-mine9876") })
	client.AssertDatabaseHas("ai_requests", db.Values{"provider": "claude", "purpose": "key_test_own_key", "ok": true, "tokens": 0, "micros": 0})

	// Once the service is off, the key waits unused and can still be removed.
	setAIServices(t, client, func(*settings.Settings) {})
	as.Get("/profile").AssertProp("aiState", "needs_key").AssertProp("aiKeys.claude", "…9876").AssertPropMissing("keyServices.1")
	as.Delete("/profile/ai-keys/claude").AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("ai_keys", db.Values{"user_id": student.ID})
}

func TestADeclinedOrBusyClaudeHandsTheQuestionOn(t *testing.T) {
	for name, answer := range map[string]httpclienttest.Response{
		"declined": claudeReply("No", 10, 1, "refusal"),
		"busy":     httpclienttest.JSON(map[string]any{"type": "error", "error": map[string]string{"type": "overloaded_error", "message": "Overloaded"}}).WithStatus(529),
		"no money": httpclienttest.JSON(map[string]any{"type": "error", "error": map[string]string{"type": "invalid_request_error", "message": "Your credit balance is too low"}}).WithStatus(400),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond(claudeURL, answer).Respond("api.groq.com/*", groqReply("From Groq."))
			c := ai.Client{ClaudeKey: "sk-ant-x", ClaudeModel: "claude-opus-5-6", MonthlyDollars: 5, GroqKey: "gsk_x", GroqModels: []string{"m"}}
			got, err := c.JSON(client.Context(), ai.Request{Purpose: "tutor", System: "s", Prompt: "p", Text: true}, nil)
			if err != nil || got != "From Groq." {
				t.Fatalf("got %q (%v)", got, err)
			}
		})
	}
}

func TestAnAdminSetsTheAIServices(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	rahim := client.Create(factories.Student)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor = false })
	if _, err := db.Table("users").WhereEq("id", rahim.ID).Update(client.Context(), db.Values{"name": "Rahim Zzyx", "phone": "01712349999"}); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"/admin/ai-services", "/admin/ai-services/people?q=Rahim"} {
		client.ActingAs(&reviewer).Get(page).AssertForbidden()
	}
	as := client.ActingAs(&admin).From("/admin/ai-services")
	as.GetJSON("/admin/ai-services/people?q=zzyx").AssertOK().AssertJSONCount("people", 1).AssertJSONPath("people.0.contact", "…9999")

	// Nothing about students' AI changes before the page is saved.
	as.Get("/admin/ai-services").AssertOK().AssertProp("settings.services.groq.own_keys", true).
		AssertProp("settings.services.claude.on", false).AssertProp("settings.claude_model", "claude-haiku-5-5")

	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"claude_key": "gsk_wrong"})).AssertRedirectBackWithErrors("claude_key")
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"claude_key": "sk-ant-oat01-plan"})).AssertRedirectBackWithErrors("claude_key")
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"claude_model": "claude-3"})).AssertRedirectBackWithErrors("claude_model")
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"claude_monthly_dollars": "0"})).AssertRedirectBackWithErrors("claude_monthly_dollars")
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"services[groq][steps_bn]": ""})).AssertRedirectBackWithErrors("services.groq.steps_bn")
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"services[groq][key_url]": "javascript:alert(1)"})).AssertRedirectBackWithErrors("services.groq.key_url")

	as.Put("/admin/ai-services", aiServicesForm(map[string]string{
		"claude_key": "sk-ant-secret-key", "services[claude][on]": "true", "services[claude][teachers]": "true",
		"services[claude][people][0]": id(rahim.ID), "services[claude][people][1]": "99999999", "services[claude][per_day]": "20",
	})).AssertRedirectBackWithoutErrors()
	saved, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	claude := saved.AIServices().Claude
	if saved.ClaudeKey != "sk-ant-secret-key" || !claude.On || !claude.Teachers || claude.Students || claude.PerDay != 20 || fmt.Sprint(claude.People) != fmt.Sprint([]int64{rahim.ID}) {
		t.Fatalf("got %+v", claude)
	}
	as.Get("/admin/ai-services").AssertOK().AssertProp("secrets.claude", "••••-key").AssertProp("people.0.name", "Rahim Zzyx").AssertDontSee("sk-ant-secret-key")
	audit, err := db.Select[string](client.Context(), "select cast(changes as text) from audit_logs where action = 'settings.ai_updated'")
	if err != nil || len(audit) != 1 || strings.Contains(audit[0], "secret") || !strings.Contains(audit[0], "claude_key") {
		t.Fatalf("got %v (%v)", audit, err)
	}

	// An empty key box keeps the key, the test uses it, and Remove takes it away.
	fake := httpclienttest.New(client).Respond(claudeURL, claudeReply(`{"ok":true}`, 10, 5, "end_turn"))
	as.Put("/admin/ai-services", aiServicesForm(nil)).AssertRedirectBackWithoutErrors()
	as.Post("/admin/ai-services/test", url.Values{"service": {"claude"}}).AssertRedirectBackWithoutErrors()
	fake.AssertSent(func(r *httpclienttest.Request) bool { return r.HasHeader("Authorization", "Bearer sk-ant-secret-key") })
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"clear[0]": "claude"})).AssertRedirectBackWithoutErrors()
	as.Post("/admin/ai-services/test", url.Values{"service": {"claude"}}).AssertRedirectBackWithErrors("claude_key")
}

func TestAnAdminTestsATypedKeyBeforeSavingIt(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	setAIServices(t, client, func(s *settings.Settings) { s.GroqKey = "gsk_old" })
	refused := httpclienttest.JSON(map[string]any{"error": map[string]string{"message": "Invalid API Key"}}).WithStatus(401)
	fake := httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		if r.HasHeader("Authorization", "Bearer gsk_new") {
			return groqReply(`{"ok":true}`)
		}
		return refused
	}))
	as := client.ActingAs(&admin).From("/admin/ai-services")
	test := func(key string) *webtest.Response {
		return as.Post("/admin/ai-services/test", url.Values{"service": {"groq"}, "key": {key}}).AssertRedirectBackWithoutErrors()
	}
	test("").AssertFlash("error", "Groq does not accept the saved key (••••_old). It may be deleted or not copied whole. "+
		"Make a new key on Groq’s website, paste it here and test it.")
	// Copying a key can bring invisible characters and a line break along.
	pasted := " \u200bgsk_\nnew\ufeff "
	test(pasted).AssertFlash("toast", "Groq accepts the key you typed. Press Save to use it.")
	if cfg, err := settings.Get(client.Context()); err != nil || cfg.GroqKey != "gsk_old" {
		t.Fatalf("testing a key changed the saved one (%v)", err)
	}
	as.Put("/admin/ai-services", aiServicesForm(map[string]string{"groq_key": pasted})).AssertRedirectBackWithoutErrors()
	before := len(fake.Sent())
	test("")
	if sent := fake.Sent()[before:]; len(sent) != 1 || !sent[0].HasHeader("Authorization", "Bearer gsk_new") {
		t.Fatalf("want 1 request with the new key, got %d", len(sent))
	}
}

func TestCostsShowWhatClaudeReallyCost(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	setAIServices(t, client, func(s *settings.Settings) { s.TakaPerDollar = 120 })
	row := models.AIRequest{Purpose: "tutor", Provider: "claude", Model: "claude-haiku-5-5", OK: true, Tokens: 1000, Micros: 500_000}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	// The page ends with yesterday.
	if _, err := db.Table("ai_requests").WhereEq("id", row.ID).Update(client.Context(), db.Values{"created_at": time.Now().Add(-24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/costs").AssertOK().AssertProp("costs.lines.0.key", "claude").AssertProp("costs.lines.0.sum", 60.0)
}
