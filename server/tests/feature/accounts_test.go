package feature_test

import (
	"context"
	"net/url"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
	"app/twofactor"
)

var sixDigits = regexp.MustCompile(`\d{6}`)

func lastCode(t *testing.T, texts *smstest.Fake) string {
	t.Helper()
	sent := texts.Sent()
	if len(sent) == 0 {
		t.Fatal("no SMS was sent")
	}

	return sixDigits.FindString(sent[len(sent)-1].Text)
}

func TestPhoneSignInIsOffUntilAnAdminTurnsItOn(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)

	client.Get("/login").AssertProp("phoneLogin", false)
	client.From("/login").Post("/phone-codes", url.Values{"phone": {"01712345678"}}).AssertNotFound()
	texts.AssertNothingSent()
}

func TestStudentsSignInWithACodeTextedToTheirPhone(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	turnOnPhoneLogin(t, client)

	client.From("/login").Post("/phone-codes", url.Values{"phone": {"017123"}}).AssertRedirectBackWithErrors("phone")
	client.From("/login").Post("/phone-codes", url.Values{"phone": {"01712-345678"}}).AssertRedirect("/login/code")
	texts.AssertSent(func(m sms.Message) bool { return m.To == "+8801712345678" })

	client.From("/login/code").Post("/login/code", url.Values{"code": {"000000"}}).AssertRedirectBackWithErrors("code")
	client.From("/login/code").Post("/login/code", url.Values{"code": {lastCode(t, texts)}}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"phone": "+8801712345678", "role": "student"})
	client.Get("/dashboard").AssertRedirect("/profile/class")
}

func TestPhoneCodesAreLimited(t *testing.T) {
	client := tests.New(t)
	smstest.New(client)
	turnOnPhoneLogin(t, client)

	client.From("/login").Post("/phone-codes", url.Values{"phone": {"01812345678"}}).AssertRedirect("/login/code")
	client.From("/login").Post("/phone-codes", url.Values{"phone": {"01812345678"}}).AssertRedirectBackWithErrors("phone")
}

func TestAdminsTurnPhoneSignInOn(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	admin := client.Create(factories.Staff(models.Admin))

	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", settingsForm(nil)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.updated", "user_id": admin.ID})

	guest := client.NewBrowser()
	guest.Get("/login").AssertProp("phoneLogin", true)
	guest.From("/login").Post("/phone-codes", url.Values{"phone": {"01712345678"}}).AssertRedirect("/login/code")
	texts.AssertSentTimes(1)

	// Students can always sign in with their password, so both extra methods may be off.
	both := settingsForm(map[string]string{"phone_login": "false", "google_login": "false"})
	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", both).AssertRedirectBackWithoutErrors()
}

func TestSettingsKeepSecretsOutOfThePage(t *testing.T) {
	client := tests.New(t)
	// AI keys need ai.settings, which only Super admin holds by default.
	admin := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.Staff(models.Reviewer))

	client.ActingAs(&reviewer).Get("/admin/settings").AssertForbidden()

	client.ActingAs(&admin).From("/admin/settings").
		Put("/admin/settings", settingsForm(map[string]string{"sms_api_key": "very-secret-sms-key", "groq_key": "gsk_live_secret", "share_site_ai": "true"})).
		AssertRedirectBackWithoutErrors()

	saved, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !saved.ShareSiteAI {
		t.Error("want the site's key shared with students once an admin says so")
	}
	if saved.SMSAPIKey != "very-secret-sms-key" || saved.GroqKey != "gsk_live_secret" {
		t.Fatalf("secrets were not saved: %+v", saved)
	}

	client.ActingAs(&admin).Get("/admin/settings").AssertOK().AssertDontSee("very-secret-sms-key").AssertDontSee("gsk_live_secret")
	client.AssertDatabaseMissing("settings", db.Values{"value": "very-secret-sms-key"})

	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", settingsForm(nil)).AssertRedirectBackWithoutErrors()
	if kept, _ := settings.Get(client.Context()); kept.SMSAPIKey != "very-secret-sms-key" {
		t.Fatal("an empty secret field must keep the saved secret")
	}

	cleared := settingsForm(nil)
	cleared.Set("clear[0]", "sms_api_key")
	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", cleared).AssertRedirectBackWithoutErrors()
	if kept, _ := settings.Get(client.Context()); kept.SMSAPIKey != "" {
		t.Fatal("clear must remove the secret")
	}
}

func TestTheHTTPGatewaySendsCodesThroughTheProvider(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	http := httpclienttest.New(client)
	http.Respond("sms.example.com/*", httpclienttest.JSON(map[string]string{"status": "ok"}))

	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", settingsForm(map[string]string{
		"sms_gateway": "http",
		"sms_url":     "https://sms.example.com/send?to={phone}&msg={message}&key={api_key}",
		"sms_api_key": "k-123",
	})).AssertRedirectBackWithoutErrors()

	client.ActingAs(&admin).From("/admin/settings").Post("/admin/sms-tests", url.Values{"phone": {"01912345678"}}).
		AssertRedirectBackWithoutErrors()
	http.AssertSent(func(r *httpclienttest.Request) bool {
		u, err := url.Parse(r.URL)
		return err == nil && u.Query().Get("to") == "8801912345678" && u.Query().Get("key") == "k-123"
	})
}

func TestStaffTurnOnTwoFactorAndAreAskedForACode(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))

	var secret string
	client.ActingAs(&admin).Get("/two-factor").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("secret", func(s string) bool { secret = s; return s != "" }).Etc()
	})

	client.ActingAs(&admin).From("/two-factor").Put("/two-factor", url.Values{"code": {"123456"}}).AssertRedirectBackWithErrors("code")
	client.ActingAs(&admin).From("/two-factor").Put("/two-factor", url.Values{"code": {totp(t, secret)}}).
		AssertRedirect("/two-factor").AssertFlash("toast", "Two-factor sign-in is on.")

	fresh, err := model.Find[models.User](client.Context(), admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !fresh.HasTwoFactor() || fresh.TwoFactorSecret.Value != secret {
		t.Fatal("want two-factor on with the confirmed secret")
	}
	client.AssertDatabaseMissing("users", db.Values{"id": admin.ID, "two_factor_secret": secret})

	again := client.NewBrowser()
	again.ActingAs(&fresh).Get("/admin").AssertRedirect("/two-factor/challenge")
	again.ActingAs(&fresh).WithoutRedirects().From("/two-factor/challenge").Post("/two-factor/challenge", url.Values{"code": {"000000"}}).
		AssertRedirectBackWithErrors("code")
	again.ActingAs(&fresh).Post("/two-factor/challenge", url.Values{"code": {totp(t, secret)}}).AssertRedirect("/admin")
	again.ActingAs(&fresh).Get("/admin").AssertOK()

	codes := fresh.TwoFactorRecoveryCodes.Value
	third := client.NewBrowser()
	third.ActingAs(&fresh).Post("/two-factor/challenge", url.Values{"recovery_code": {codes[0]}}).AssertRedirect("/admin")
	spent, err := model.Find[models.User](client.Context(), admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(spent.TwoFactorRecoveryCodes.Value) != len(codes)-1 {
		t.Fatal("a used recovery code must be removed")
	}
	fourth := client.NewBrowser()
	fourth.ActingAs(&spent).From("/two-factor/challenge").Post("/two-factor/challenge", url.Values{"recovery_code": {codes[0]}}).
		AssertRedirectBackWithErrors("recovery_code")
}

func TestAdminsCanRequireTwoFactorForStaff(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	teacher := client.Create(factories.Staff(models.Teacher))

	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", settingsForm(map[string]string{"staff_two_factor": "true"})).
		AssertRedirectBackWithErrors("staff_two_factor")

	required := settings.Defaults()
	required.StaffTwoFactor = true
	if err := settings.Save(client.Context(), required, &admin); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&teacher).Get("/admin/questions").AssertRedirect("/two-factor")
	client.ActingAs(&teacher).Get("/two-factor").AssertOK().AssertProp("required", true)
}

func TestSuperAdminsCanOverrideTheGlobalTwoFactorPolicyPerStaffMember(t *testing.T) {
	client := tests.New(t)
	superAdmin := client.Create(factories.SuperAdmin)
	admin := client.Create(factories.Staff(models.Admin))
	optional := client.Create(factories.Staff(models.Teacher))
	required := client.Create(factories.Staff(models.Reviewer))
	inherited := client.Create(factories.Staff(models.ContentManager))

	cfg := settings.Defaults()
	cfg.StaffTwoFactor = true
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &optional, db.Values{"two_factor_policy": models.TwoFactorOptional}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &required, db.Values{"two_factor_policy": models.TwoFactorRequired}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&optional).Get("/admin").AssertOK()
	client.ActingAs(&required).Get("/admin").AssertRedirect("/two-factor")
	client.ActingAs(&required).Get("/two-factor").AssertOK().AssertProp("required", true)

	cfg.StaffTwoFactor = false
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&inherited).Get("/admin").AssertOK()
	client.ActingAs(&required).Get("/admin").AssertRedirect("/two-factor")

	client.ActingAs(&superAdmin).From("/admin/users").Put("/admin/users/"+id(inherited.ID)+"/two-factor", url.Values{
		"two_factor_policy": {"unexpected"},
	}).AssertRedirectBackWithErrors("two_factor_policy")

	client.ActingAs(&superAdmin).From("/admin/users").Put("/admin/users/"+id(inherited.ID)+"/two-factor", url.Values{
		"two_factor_policy": {models.TwoFactorRequired},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": inherited.ID, "two_factor_policy": models.TwoFactorRequired})

	freshInherited, err := model.Find[models.User](client.Context(), inherited.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&freshInherited).Get("/admin").AssertRedirect("/two-factor")
	client.ActingAs(&admin).Put("/admin/users/"+id(inherited.ID)+"/two-factor", url.Values{
		"two_factor_policy": {models.TwoFactorOptional},
	}).AssertForbidden()
}

func TestOnlySuperAdminsCanChangeTheGlobalTwoFactorPolicy(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))

	client.ActingAs(&admin).Put("/admin/settings", settingsForm(map[string]string{
		"staff_two_factor": "true",
	})).AssertForbidden()

	superAdmin := client.Create(factories.SuperAdmin)
	client.ActingAs(&superAdmin).From("/admin/settings").Put("/admin/settings", settingsForm(map[string]string{
		"staff_two_factor": "true",
	})).AssertRedirectBackWithErrors("staff_two_factor")
}

func TestOptionalStaffCanDisableTwoFactorOnlyAfterPassingTheChallenge(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.Staff(models.Teacher))
	secret, _ := twofactor.NewSecret()
	if err := model.Update(client.Context(), &staff, db.Values{
		"two_factor_policy":         models.TwoFactorOptional,
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": []string{"aaaa-bbbb"},
		"two_factor_confirmed_at":   time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	cfg := settings.Defaults()
	cfg.StaffTwoFactor = true
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&staff).Get("/two-factor").AssertOK().AssertProp("required", false)
	client.NewBrowser().ActingAs(&staff).Delete("/two-factor").AssertRedirect("/two-factor/challenge")

	browser := client.NewBrowser().ActingAs(&staff)
	browser.Post("/two-factor/challenge", url.Values{"code": {totp(t, secret)}}).
		AssertRedirect("/admin")
	browser.Delete("/two-factor").AssertRedirect("/two-factor")
	client.AssertDatabaseHas("users", db.Values{"id": staff.ID, "two_factor_confirmed_at": nil})
}

func TestAdminsResetAUsersTwoFactor(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	teacher := client.Create(factories.Staff(models.Teacher))
	secret, _ := twofactor.NewSecret()
	if err := model.Update(client.Context(), &teacher, db.Values{
		"two_factor_secret": secret, "two_factor_recovery_codes": []string{"a"}, "two_factor_confirmed_at": time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).From("/admin/staff").Put("/admin/staff/"+id(teacher.ID), url.Values{"role": {"content_manager"}, "reset_two_factor": {"true"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": teacher.ID, "role": "content_manager", "two_factor_confirmed_at": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.updated", "subject_id": teacher.ID})
	client.ActingAs(&admin).Get("/admin/audit").AssertOK().AssertProp("logs.total", 1)
}

func TestSuperAdminsManageTwoFactorFromUsersActions(t *testing.T) {
	client := tests.New(t)
	superAdmin := client.Create(factories.SuperAdmin)
	admin := client.Create(factories.Staff(models.Admin))
	staff := client.Create(factories.Staff(models.Teacher))
	secret, _ := twofactor.NewSecret()
	if err := model.Update(client.Context(), &staff, db.Values{
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": []string{"aaaa-bbbb"},
		"two_factor_confirmed_at":   time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&superAdmin).Get("/admin/users?search="+url.QueryEscape(*staff.Email)).
		AssertOK().
		AssertProp("can.super", true).
		AssertProp("users.data.0.two_factor_policy", models.TwoFactorInherit)

	client.ActingAs(&superAdmin).From("/admin/users").Put("/admin/users/"+id(staff.ID)+"/two-factor", url.Values{
		"two_factor_policy": {models.TwoFactorOptional},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": staff.ID, "two_factor_policy": models.TwoFactorOptional})

	client.ActingAs(&superAdmin).From("/admin/users").Put("/admin/users/"+id(staff.ID)+"/two-factor", url.Values{
		"reset_two_factor": {"true"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": staff.ID, "two_factor_confirmed_at": nil})

	client.ActingAs(&admin).Put("/admin/users/"+id(staff.ID)+"/two-factor", url.Values{
		"two_factor_policy": {models.TwoFactorRequired},
	}).AssertForbidden()
}

// settingsForm is the settings page as saved with the defaults, with some fields changed.
func settingsForm(change map[string]string) url.Values {
	form := url.Values{
		"google_login": {"true"}, "registration": {"true"}, "phone_login": {"true"}, "sms_gateway": {"log"}, "sms_method": {"GET"},
		"otp_message": {"Your Prostuti code is {code}."}, "otp_minutes": {"5"}, "otp_per_day": {"5"},
		"student_ai": {"true"}, "ai_practice_per_day": {"5"}, "tutor_per_day": {"30"},
	}
	for k, v := range change {
		form.Set(k, v)
	}

	return form
}

func totp(t *testing.T, secret string) string {
	t.Helper()
	code, err := twofactor.Code(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	return code
}

func turnOnPhoneLogin(t *testing.T, client interface{ Context() context.Context }) {
	t.Helper()
	s := settings.Defaults()
	s.PhoneLogin = true
	if err := settings.Save(client.Context(), s, nil); err != nil {
		t.Fatal(err)
	}
}
