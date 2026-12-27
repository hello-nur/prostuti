package feature_test

import (
	"encoding/json"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/settings"
	"app/tests"
)

// Question pools, the student menu, parents, IELTS and more are kept with the settings but have their own pages.
func TestSavingSettingsKeepsWhatOtherPagesManage(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	changeSettings(t, client, func(s *settings.Settings) {
		s.StaffTwoFactor = false
		s.Pool.Subjects = []string{"ssc_phy"}
		s.Board.QuestionsPerDay = 7
	})
	read := func() map[string]any {
		s, err := settings.Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		values := map[string]any{}
		if err := json.Unmarshal(body, &values); err != nil {
			t.Fatal(err)
		}
		return values
	}

	before := read()
	client.ActingAs(&admin).From("/admin/settings").
		Put("/admin/settings", settingsForm(map[string]string{"support_phone": "01712345678"})).
		AssertRedirectBackWithoutErrors()
	after := read()

	if after["support_phone"] != "01712345678" {
		t.Fatalf("the page's own field was not saved: %v", after["support_phone"])
	}
	for _, key := range []string{
		"study", "app", "public", "community", "leagues", "notifications", "cq_marking", "pool", "ielts_per_day",
		"speaking_per_day", "speaking_seconds", "transcribe_model", "ielts_for_all", "portal", "parents", "board",
		"adaptive", "snap_per_day", "ai_taka_per_million", "sms_taka", "student_ai", "tutor_per_day", "claude_model", "groq_key", "server_taka_per_month",
	} {
		if before[key] == nil || !reflect.DeepEqual(before[key], after[key]) {
			t.Errorf("saving Settings changed %s from %v to %v", key, before[key], after[key])
		}
	}
}

// A model's display name, such as "Gemini 4", is not something the provider's API accepts.
func TestSettingsRefuseModelNamesThatAreNotIDs(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor = false })
	save := func(field, value string) *webtest.Response {
		return client.ActingAs(&admin).From("/admin/ai-services").
			Put("/admin/ai-services", aiServicesForm(map[string]string{field: value}))
	}

	for _, wrong := range [][2]string{
		{"gemini_models[0]", "Gemini 4"}, {"gemini_models[0]", "openai/gpt-oss-120b"},
		{"groq_models[0]", "GPT OSS 120B"}, {"groq_models[0]", "gemini-flash-latest"},
	} {
		save(wrong[0], wrong[1]).AssertRedirectBackWithErrors(strings.TrimSuffix(wrong[0], "[0]"))
	}
	save("gemini_models[0]", "gemini-flash-latest").AssertRedirectBackWithoutErrors()
	save("groq_models[0]", "openai/gpt-oss-120b").AssertRedirectBackWithoutErrors()
}

// A wrong name saved before the check must not stop an admin from saving something else.
func TestAWrongModelSavedBeforeDoesNotBlockOtherSettings(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	changeSettings(t, client, func(s *settings.Settings) {
		s.StaffTwoFactor = false
		s.GeminiModels = []string{"Gemini 4"}
	})

	client.ActingAs(&admin).Get("/admin/ai-services").AssertInertia("Admin/AIServices").
		AssertProp("modelProblems.groq_models", "").
		AssertProp("modelProblems.gemini_models", "“Gemini 4” is not a Gemini model ID, so Gemini cannot use it. "+
			"An ID has no spaces and looks like gemini-flash-latest. If you are not sure, leave this box empty.")
	client.ActingAs(&admin).From("/admin/ai-services").
		Put("/admin/ai-services", aiServicesForm(map[string]string{"gemini_models[0]": "Gemini 4", "tutor_per_day": "7"})).
		AssertRedirectBackWithoutErrors()
	s, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if s.TutorPerDay != 7 {
		t.Fatalf("the limit was not saved: %d", s.TutorPerDay)
	}
}

func TestEmailResetNeedsAKeyAndASender(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	save := func(fields map[string]string) *webtest.Response {
		return client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", settingsForm(fields))
	}
	save(map[string]string{"email_reset": "true"}).AssertRedirectBackWithErrors("email_reset")
	save(map[string]string{"email_reset": "true", "mail_key": "re_secret_1234", "mail_from": "no-reply@prostuti.test"}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get("/admin/settings").AssertProp("secrets.mail_key", "••••1234").AssertPropMissing("settings.mail_key")
	logged, err := db.Table("audit_logs").WhereRaw("changes::text like '%re_secret%'").Exists(client.Context())
	if err != nil || logged {
		t.Fatalf("the key is in the audit log (%v)", err)
	}

	// The site sends with that key and sender.
	api := httpclienttest.New(client).Respond("api.resend.com/*", httpclienttest.JSON(map[string]string{"id": "1"}))
	client.ActingAs(&admin).From("/admin/settings").Post("/admin/email-tests", url.Values{"email": {"nur@example.com"}}).AssertRedirectBackWithoutErrors()
	api.AssertSent(func(r *httpclienttest.Request) bool {
		return r.Header.Get("Authorization") == "Bearer re_secret_1234" && strings.Contains(string(r.Body), "no-reply@prostuti.test")
	})
}
