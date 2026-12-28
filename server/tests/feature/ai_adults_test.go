package feature_test

import (
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestAFreeServiceWorksWithoutAKey(t *testing.T) {
	client := tests.New(t)
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	setAIServices(t, client, func(s *settings.Settings) {
		s.AddedAI = []settings.AddedAI{kilo(func(a *settings.AddedAI) { a.APIKey = "" })}
	})
	as := client.ActingAs(&admin).From("/admin/ai-services")
	form := func(noKey, free string) url.Values {
		return aiServicesForm(map[string]string{
			"added[0][key]": "kilo-abc", "added[0][title]": "Kilo", "added[0][address]": "https://ai-gateway.kilo.ai/api/v1", "added[0][model]": "kilo-auto/free",
			"added[0][no_key]": noKey, "added[0][service][on]": "true", "added[0][service][free]": free, "added[0][service][students]": "true",
			"added[0][input]": "1", "added[0][output]": "1", "added[0][monthly_dollars]": "5",
		})
	}
	status := http.StatusOK
	fake := httpclienttest.New(client).Respond("ai-gateway.kilo.ai/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		if status != http.StatusOK {
			return httpclienttest.Status(status)
		}
		return chatReply(`{"ok":true}`, 10, 5)
	}))
	test := func() {
		as.Post("/admin/ai-services/test", url.Values{"service": {"kilo-abc"}}).AssertRedirectBackWithoutErrors()
	}

	as.Put("/admin/ai-services", form("false", "true")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/ai-services/test", url.Values{"service": {"kilo-abc"}}).AssertRedirectBackWithErrors("kilo-abc_key")
	// A paid service always needs a key.
	as.Put("/admin/ai-services", form("true", "false")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/ai-services/test", url.Values{"service": {"kilo-abc"}}).AssertRedirectBackWithErrors("kilo-abc_key")
	if len(fake.Sent()) != 0 {
		t.Fatal("want nothing sent without a key")
	}

	as.Put("/admin/ai-services", form("true", "true")).AssertRedirectBackWithoutErrors()
	test()
	if sent := fake.Sent(); len(sent) != 1 || len(sent[0].Header.Values("Authorization")) != 0 {
		t.Fatalf("want 1 request with no key, got %d", len(sent))
	}
	access, _, err := actions.StudentAI(client.Context(), student.ID)
	if err != nil || !access.Client.Can(ai.PartTutor) {
		t.Fatalf("the student cannot use it (%v)", err)
	}
	access.Client.SetKey("kilo-abc", "")
	if access.Client.Configured() {
		t.Fatal("a service that is left out still answers")
	}
	status = http.StatusUnauthorized
	as.Post("/admin/ai-services/test", url.Values{"service": {"kilo-abc"}}).AssertRedirectBackWithoutErrors().
		AssertFlash("error", "Kilo does not answer without a key. Add a key, or use only its free models.")
}

func TestAServiceForAdultsAsksStudentsForTheirBirthDate(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	place := func(level, track string) models.User {
		t.Helper()
		user := client.Create(factories.Student)
		if _, err := db.Table("students").WhereEq("user_id", user.ID).Update(client.Context(), db.Values{"level": level, "track": track}); err != nil {
			t.Fatal(err)
		}
		return user
	}
	grown, college, school, picked := place("jobs", "bcs"), place("hsc", "hsc-science"), place("ssc", "ssc-science"), place("ssc", "ssc-science")
	share := func(adultsOnly bool) {
		t.Helper()
		setAIServices(t, client, func(s *settings.Settings) {
			s.AI.Groq.OwnKeys = false
			s.AddedAI = []settings.AddedAI{kilo(func(a *settings.AddedAI) {
				a.APIKey, a.NoKey = "", true
				a.Service.Students, a.Service.AdultsOnly, a.Service.People = true, adultsOnly, []int64{picked.ID}
			})}
		})
	}
	can := func(user models.User) error {
		_, _, err := actions.StudentAI(client.Context(), user.ID)
		return err
	}
	save := func(user models.User, day string) {
		t.Helper()
		client.ActingAs(&user).From("/profile?section=ai").Put("/profile/birth-date", url.Values{"born_on": {day}}).AssertRedirectBackWithoutErrors()
	}

	share(false)
	for _, user := range []models.User{grown, college, school, picked} {
		if err := can(user); err != nil {
			t.Fatal(err)
		}
	}

	share(true)
	if err := can(picked); err != nil {
		t.Fatalf("want people an admin picked let in, got %v", err)
	}
	if err := can(grown); !errors.Is(err, actions.ErrNoAIAge) {
		t.Fatalf("got %v", err)
	}
	if err := can(school); !errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrNoAIAge) {
		t.Fatalf("a school student is not asked, got %v", err)
	}
	client.ActingAs(&grown).Get("/profile?section=ai").AssertOK().AssertProp("asksBirthDate", true).AssertProp("aiState", "needs_key")
	client.ActingAs(&school).Get("/profile?section=ai").AssertOK().AssertProp("asksBirthDate", false)

	for _, day := range []string{"", "soon", "2026-01-01", "1890-01-01"} {
		client.ActingAs(&grown).From("/profile").Put("/profile/birth-date", url.Values{"born_on": {day}}).AssertRedirectBackWithErrors("born_on")
	}
	save(grown, "2008-12-28")   // 18 today.
	save(college, "2008-12-29") // 18 tomorrow.
	save(school, "2000-01-01")
	client.ActingAs(&college).From("/profile").Put("/profile/birth-date", url.Values{"born_on": {"2000-01-01"}}).AssertRedirectBackWithErrors("born_on")
	client.ActingAs(&grown).Get("/profile?section=ai").AssertProp("asksBirthDate", false).AssertProp("aiState", "on")
	if err := can(grown); err != nil {
		t.Fatal(err)
	}
	for _, user := range []models.User{college, school} {
		if err := can(user); !errors.Is(err, actions.ErrStudyAIOff) {
			t.Fatalf("got %v", err)
		}
	}
	client.TravelTo(now.AddDate(0, 0, 1))
	if err := can(college); err != nil {
		t.Fatalf("want them let in on their birthday, got %v", err)
	}
}
