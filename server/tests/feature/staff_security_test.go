package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
	"app/twofactor"
)

func TestNewInstallsAskStaffToSetUpTwoFactor(t *testing.T) {
	client := tests.Fresh(t)
	teacher := client.Create(factories.Staff(models.Teacher))
	student := client.Create(factories.Student)

	if !settings.Defaults().StaffTwoFactor {
		t.Fatal("two-factor for staff must be on by default")
	}
	client.ActingAs(&teacher).Get("/admin").AssertRedirect("/two-factor")
	client.ActingAs(&teacher).Get("/two-factor").AssertOK().AssertProp("required", true)
	client.ActingAs(&student).Get("/dashboard").AssertOK()
}

func TestStaffAreSignedOutAfterTheSessionLengthWithoutARequest(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	changeSettings(t, client, func(s *settings.Settings) { s.StaffSessionMinutes = 30 })

	browser := client.NewBrowser()
	browser.Post("/staff/login", url.Values{"email": {*reviewer.Email}, "password": {"password"}, "remember": {"true"}}).
		AssertRedirect("/admin").
		AssertCookieMissing("remember_web")
	browser.Get("/admin").AssertOK()

	client.Travel(29 * time.Minute)
	browser.Get("/admin").AssertOK()

	client.Travel(29 * time.Minute)
	browser.Get("/admin").AssertOK()

	client.Travel(31 * time.Minute)
	browser.Get("/admin").AssertRedirect("/staff/login")
	browser.Get("/admin").AssertRedirect("/login")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.session_expired", "subject_id": reviewer.ID})
}

func TestStaffSessionsLastWhileTheSettingIsOff(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	changeSettings(t, client, func(s *settings.Settings) { s.StaffSessionMinutes = 0 })

	browser := client.NewBrowser()
	browser.Post("/staff/login", url.Values{"email": {*reviewer.Email}, "password": {"password"}}).AssertRedirect("/admin")
	client.Travel(90 * time.Minute)
	browser.Get("/admin").AssertOK()
}

func TestStudentsAreNotSignedOutByTheStaffSessionLength(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffSessionMinutes = 5 })

	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"login": {*student.Email}, "password": {"password"}}).AssertRedirect("/dashboard")
	client.Travel(10 * time.Minute)
	browser.Get("/dashboard").AssertOK()
}

func TestFailedStaffSignInsAreAudited(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	student := client.Create(factories.Student)

	client.From("/login").Post("/login", url.Values{"login": {*reviewer.Email}, "password": {"wrong-password"}}).
		AssertRedirectBackWithErrors("login")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.sign_in_failed", "subject_id": reviewer.ID})

	// Students' typos are not staff security events.
	client.From("/login").Post("/login", url.Values{"login": {*student.Email}, "password": {"wrong-password"}}).
		AssertRedirectBackWithErrors("login")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "staff.sign_in_failed", "subject_id": student.ID})

	secret, _ := twofactor.NewSecret()
	if err := model.Update(client.Context(), &reviewer, db.Values{
		"two_factor_secret": secret, "two_factor_recovery_codes": []string{"aaaa-bbbb"}, "two_factor_confirmed_at": time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	browser := client.NewBrowser()
	browser.ActingAs(&reviewer).From("/two-factor/challenge").Post("/two-factor/challenge", url.Values{"code": {"000000"}}).
		AssertRedirectBackWithErrors("code")
	browser.ActingAs(&reviewer).From("/two-factor/challenge").Post("/two-factor/challenge", url.Values{"recovery_code": {"nope"}}).
		AssertRedirectBackWithErrors("recovery_code")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.two_factor_failed", "subject_id": reviewer.ID})
	client.AssertDatabaseCount("audit_logs", 3)
}

func TestTheUsersScreenShowsLastSignIn(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.Staff(models.Reviewer))

	client.NewBrowser().Post("/staff/login", url.Values{"email": {*reviewer.Email}, "password": {"password"}}).AssertRedirect("/admin")
	client.ActingAs(&admin).Get("/admin/users?search="+url.QueryEscape(*reviewer.Email)).AssertOK().
		AssertProp("users.data.0.id", reviewer.ID).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("users.data.0.last_login_at", func(at string) bool { return at != "" }).Etc()
		})
}
