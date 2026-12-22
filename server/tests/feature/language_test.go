package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/lang"
	"app/settings"
	"app/tests"
)

func TestAStudentChoosesOneLanguage(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	// Bangla until they choose, on the pages and in the app's profile.
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("lang", "bn").AssertSee(`<html lang="bn">`)
	tokenBrowser(t, client, &student).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("language", "bn")

	client.ActingAs(&student).From("/profile").Put("/language", url.Values{"language": {"en"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "language": "en"})
	english := "en"
	student.Language = &english
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("lang", "en").AssertSee(`<html lang="en">`)
	tokenBrowser(t, client, &student).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("language", "en")

	client.ActingAs(&student).From("/profile").Put("/language", url.Values{"language": {"fr"}}).
		AssertRedirectBackWithErrors("language")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "language": "en"})
}

func TestAVisitorsLanguageIsKeptInTheBrowser(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertProp("lang", "bn")
	client.From("/login").Put("/language", url.Values{"language": {"en"}}).AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertProp("lang", "en")
}

func TestTheAdminSetsTheLanguagePeopleStartWith(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)

	// The admin panel stays in English whatever the default is.
	client.ActingAs(&admin).Get("/admin/student-portal").AssertOK().AssertProp("lang", "en").AssertProp("portal.language", "bn")

	form := settings.DefaultPortal()
	form.Language = "en"
	client.ActingAs(&admin).From("/admin/student-portal").PutJSON("/admin/student-portal", form)
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("lang", "en")

	// A student's own choice wins over the default.
	bangla := "bn"
	student.Language = &bangla
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("lang", "bn")

	form.Language = "fr"
	client.ActingAs(&admin).From("/admin/student-portal").PutJSON("/admin/student-portal", form).AssertUnprocessable()
}

func TestMessagesComeInTheStudentsLanguage(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	saves := func(toast string) {
		t.Helper()
		client.ActingAs(&student).From("/profile").Put("/profile", url.Values{"name": {"Rahim"}}).
			AssertRedirect("/profile").AssertFlash("toast", toast)
	}

	saves("প্রোফাইল সংরক্ষিত হয়েছে।")
	client.ActingAs(&student).From("/profile").Put("/profile", url.Values{"name": {""}})
	client.ActingAs(&student).Get("/profile").AssertProp("errors.name", lang.In(lang.Bangla, "The name field is required."))

	english := "en"
	student.Language = &english
	saves("Profile saved.")
	client.ActingAs(&student).From("/profile").Put("/profile", url.Values{"name": {""}})
	client.ActingAs(&student).Get("/profile").AssertProp("errors.name", "The name field is required.")
}
