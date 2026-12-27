package feature_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/lang"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestAStudentChoosesOneLanguage(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	// Bangla until they choose, on the pages and in the app's profile.
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("lang", "bn").AssertSee(`<html lang="bn"`)
	tokenBrowser(t, client, &student).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("language", "bn")

	client.ActingAs(&student).From("/profile").Put("/language", url.Values{"language": {"en"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "language": "en"})
	english := "en"
	student.Language = &english
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("lang", "en").AssertSee(`<html lang="en"`)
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
	client.ActingAs(&student).From("/profile").Put("/profile", url.Values{"name": {""}}).
		AssertProp("errors.name", lang.In(lang.Bangla, "The name field is required."))

	english := "en"
	student.Language = &english
	saves("Profile saved.")
	client.ActingAs(&student).From("/profile").Put("/profile", url.Values{"name": {""}}).
		AssertProp("errors.name", "The name field is required.")
}

func TestSavedTitlesNameSubjectsInTheReadersLanguage(t *testing.T) {
	client := tests.New(t)
	for _, c := range []struct{ en, bn string }{
		{"Practice: Physics", "Practice: পদার্থবিজ্ঞান"},
		{"Mock test: Physics, Chemistry and 2 more", "Mock test: পদার্থবিজ্ঞান, রসায়ন and 2 more"},
		{"Practice: Physics (Dhaka board 2023)", "Practice: পদার্থবিজ্ঞান (Dhaka board 2023)"},
		// A comma inside a subject's name does not split it.
		{"AI test: Finance, Banking & Insurance, Physics", "AI test: ফিন্যান্স, ব্যাংকিং ও বিমা, পদার্থবিজ্ঞান"},
		{"Physics — Vectors", "পদার্থবিজ্ঞান — Vectors"},
		{"Physics", "পদার্থবিজ্ঞান"},
		// What a person typed stays, even when it begins with a subject.
		{"Physics homework 3", "Physics homework 3"},
		{"Practice: Physics homework", "Practice: Physics homework"},
	} {
		bn, en, same := c.en, c.bn, c.bn
		if err := errors.Join(
			actions.SubjectsIn(client.Context(), true, &bn, &same), actions.SubjectsIn(client.Context(), false, &en),
		); err != nil {
			t.Fatal(err)
		}
		if bn != c.bn || en != c.en || same != c.bn {
			t.Errorf("want %q and %q, got %q, %q and %q", c.bn, c.en, bn, en, same)
		}
	}

	student := client.Create(factories.Student)
	made := models.Attempt{UserID: student.ID, Mode: models.Practice, Title: "Practice: Physics", StartedAt: time.Now()}
	if err := model.Create(client.Context(), &made); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/dashboard").AssertProp("recent.0.title", "Practice: পদার্থবিজ্ঞান").
		AssertProp("unfinished.title", "Practice: পদার্থবিজ্ঞান")
	client.ActingAs(&student).Get("/tests").AssertProp("attempts.data.0.title", "Practice: পদার্থবিজ্ঞান")
	client.ActingAs(&student).Get("/tests/"+id(made.ID)).AssertProp("attempt.title", "Practice: পদার্থবিজ্ঞান")
	// The saved title is not touched, and the app still gets it.
	client.AssertDatabaseHas("attempts", db.Values{"id": made.ID, "title": "Practice: Physics"})
}
