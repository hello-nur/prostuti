package feature_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/smstest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func changeSettings(t *testing.T, client interface{ Context() context.Context }, change func(*settings.Settings)) {
	t.Helper()
	s := settings.Defaults()
	change(&s)
	if err := settings.Save(client.Context(), s, nil); err != nil {
		t.Fatal(err)
	}
}

// shareSiteAI lets students without a key of their own use the site's, with the daily limits from Settings.
func shareSiteAI(t *testing.T, client interface{ Context() context.Context }) {
	t.Helper()
	s, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	s.ShareSiteAI = true
	if err := settings.Save(client.Context(), s, nil); err != nil {
		t.Fatal(err)
	}
}

func signUp(phone string) url.Values {
	return url.Values{"name": {"Rahim Uddin"}, "phone": {phone}, "password": {"secret-pass"}}
}

func TestStudentsRegisterWithTheirPhoneAndSignInWithAPassword(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)

	client.Get("/register").AssertOK().AssertInertia("Auth/Register").AssertProp("open", true)
	client.From("/register").Post("/register", signUp("01712")).AssertRedirectBackWithErrors("phone").AssertGuest()

	client.From("/register").Post("/register", signUp("01712-345678")).AssertRedirect("/dashboard").AssertAuthenticated()
	client.AssertDatabaseHas("users", db.Values{"phone": "+8801712345678", "name": "Rahim Uddin", "role": "student", "phone_verified_at": nil})
	texts.AssertNothingSent()
	client.Get("/dashboard").AssertRedirect("/profile/class")

	guest := client.NewBrowser()
	guest.From("/register").Post("/register", signUp("01712345678")).AssertRedirectBackWithErrors("phone")
	guest.From("/login").Post("/login", url.Values{"login": {"01712345678"}, "password": {"wrong-pass"}}).
		AssertRedirectBackWithErrors("login").AssertGuest()
	guest.From("/login").Post("/login", url.Values{"login": {"01712 345678"}, "password": {"secret-pass"}}).
		AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestStudentsSignInWithTheirEmailToo(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	client.From("/login").Post("/login", url.Values{"login": {"someone"}, "password": {"password"}}).AssertRedirectBackWithErrors("login")
	client.From("/login").Post("/login", url.Values{"login": {strings.ToUpper(*student.Email)}, "password": {"password"}}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&student)
}

func TestAdminsCloseRegistration(t *testing.T) {
	client := tests.New(t)
	changeSettings(t, client, func(s *settings.Settings) { s.Registration = false })

	client.Get("/login").AssertProp("registration", false)
	client.Get("/register").AssertProp("open", false)
	client.From("/register").Post("/register", signUp("01712345678")).AssertRedirect("/register").AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"phone": "+8801712345678"})
}

func TestSMSVerificationHoldsNewStudentsUntilTheyTypeTheCode(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	changeSettings(t, client, func(s *settings.Settings) { s.SMSVerify = true })

	client.From("/register").Post("/register", signUp("01812345678")).AssertRedirect("/dashboard")
	texts.AssertSentTimes(1)
	client.Get("/dashboard").AssertRedirect("/verify-phone")
	client.Get("/verify-phone").AssertInertia("Auth/VerifyPhone").AssertProp("phone", "+8801812345678")

	client.From("/verify-phone").Post("/verify-phone", url.Values{"code": {"000000"}}).AssertRedirectBackWithErrors("code")
	client.From("/verify-phone").Post("/verify-phone", url.Values{"code": {lastCode(t, texts)}}).AssertRedirect("/dashboard")
	client.AssertDatabaseMissing("users", db.Values{"phone": "+8801812345678", "phone_verified_at": nil})
	client.Get("/dashboard").AssertRedirect("/profile/class")
}

func TestEmailVerificationAsksForAnEmailAndHoldsStudentsUntilTheyOpenTheLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	changeSettings(t, client, func(s *settings.Settings) { s.EmailVerify = true })

	client.From("/register").Post("/register", signUp("01912345678")).AssertRedirectBackWithErrors("email")

	form := signUp("01912345678")
	form.Set("email", "Rahim@Example.com")
	client.From("/register").Post("/register", form).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertRedirect("/email/verify")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	client.Get(link.RequestURI()).AssertRedirect("/dashboard")
	client.AssertDatabaseMissing("users", db.Values{"email": "rahim@example.com", "email_verified_at": nil})
}

func TestStaffAreNeverHeldBackByVerification(t *testing.T) {
	client := tests.New(t)
	changeSettings(t, client, func(s *settings.Settings) { s.SMSVerify, s.EmailVerify = true, true })
	teacher := client.Create(factories.Staff(models.Teacher), func(u *models.User) { u.EmailVerifiedAt = nil; u.Phone = new("+8801512345678") })

	client.ActingAs(&teacher).Get("/dashboard").AssertRedirect("/admin")
}

func TestForgottenPasswordsAreResetWithATextedCode(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	changeSettings(t, client, func(s *settings.Settings) { s.SMSVerify = true })
	student := client.Create(factories.Student, func(u *models.User) { u.Phone = new("+8801612345678") })

	client.Get("/forgot-password").AssertInertia("Auth/ForgotPassword").AssertProp("bySMS", true).AssertProp("byEmail", false)
	client.From("/forgot-password").Post("/forgot-password", url.Values{"login": {"01612345678"}}).AssertRedirect("/forgot-password/code")
	texts.AssertSentTimes(1)

	wrong := url.Values{"code": {"000000"}, "password": {"brand-new-pass"}}
	client.From("/forgot-password/code").Post("/forgot-password/code", wrong).AssertRedirectBackWithErrors("code").AssertGuest()
	right := url.Values{"code": {lastCode(t, texts)}, "password": {"brand-new-pass"}}
	client.From("/forgot-password/code").Post("/forgot-password/code", right).AssertRedirect("/dashboard").AssertAuthenticatedAs(&student)

	client.NewBrowser().From("/login").Post("/login", url.Values{"login": {"01612345678"}, "password": {"brand-new-pass"}}).
		AssertRedirect("/dashboard")

	// A number without an account gets the same answer and no SMS.
	client.NewBrowser().From("/forgot-password").Post("/forgot-password", url.Values{"login": {"01312345678"}}).
		AssertRedirect("/forgot-password/code")
	texts.AssertSentTimes(1)
}

func TestForgottenPasswordsNeedSMSOrEmailTurnedOn(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	client.Create(factories.Student, func(u *models.User) { u.Phone = new("+8801612345678") })

	client.Get("/forgot-password").AssertProp("bySMS", false).AssertProp("byEmail", false)
	client.From("/forgot-password").Post("/forgot-password", url.Values{"login": {"01612345678"}}).AssertRedirectBackWithErrors("login")
	texts.AssertNothingSent()
}

func TestResetLinksGoOnlyToVerifiedEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	changeSettings(t, client, func(s *settings.Settings) { s.EmailVerify = true })
	verified := client.Create(factories.Student)
	unverified := client.Create(factories.Student.State(factories.Unverified))

	client.From("/forgot-password").Post("/forgot-password", url.Values{"login": {*unverified.Email}}).AssertRedirect("/forgot-password")
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"login": {*verified.Email}}).AssertRedirect("/forgot-password")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertInertia("Auth/ResetPassword").AssertProp("expired", false)
	client.Post("/reset-password", url.Values{"token": {token}, "email": {*verified.Email}, "password": {"brand-new-pass"}}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&verified)

	fresh, err := model.Query[models.User]().Find(client.Context(), verified.ID)
	if err != nil || fresh.Password == nil || *fresh.Password == *verified.Password {
		t.Fatalf("password was not changed: %v", err)
	}
}

func TestAnOptionalEmailCanResetThePassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	changeSettings(t, client, func(s *settings.Settings) { s.EmailReset = true })
	student := client.Create(factories.Student.State(factories.Unverified))

	// Nothing stops the student from studying, but Home offers to confirm the email.
	client.ActingAs(&student).Get("/dashboard").AssertInertia("Dashboard").AssertProp("addEmail", true)

	client.ActingAs(&student).From("/profile").Put("/profile/email", url.Values{"email": {"new@example.com"}, "current_password": {"wrong-one"}}).
		AssertRedirectBackWithErrors("current_password")
	other := client.Create(factories.Student)
	client.ActingAs(&student).From("/profile").Put("/profile/email", url.Values{"email": {*other.Email}, "current_password": {"password"}}).
		AssertRedirectBackWithErrors("email")
	client.ActingAs(&student).From("/profile").Put("/profile/email", url.Values{"email": {"New@example.com"}, "current_password": {"password"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "email": "new@example.com", "email_verified_at": nil})
	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 1 {
		t.Fatalf("queued %d confirmation emails, want one", len(sent))
	}
}

func TestAnEmailCannotBeAddedWhileTheSiteSendsNone(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	client.ActingAs(&student).Put("/profile/email", url.Values{"email": {"new@example.com"}, "current_password": {"password"}}).AssertForbidden()
	client.ActingAs(&student).Get("/dashboard").AssertProp("addEmail", false)
}
