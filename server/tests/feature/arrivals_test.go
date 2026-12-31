package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/arrivals"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestVisitsFromSearchAndRobotsAreCounted(t *testing.T) {
	client := tests.New(t)
	visit := func(path, referer, agent string) {
		client.NewBrowser().WithHeader("Referer", referer).WithHeader("User-Agent", agent).Get(path)
	}
	const person = "Mozilla/5.0 (Linux; Android 14) Chrome/143.0 Mobile Safari/537.36"
	visit("/learn", "https://www.google.com/", person)
	visit("/learn", "https://www.google.com.bd/", person)
	visit("/", "https://chatgpt.com/", person)
	visit("/learn", "http://localhost/", person)
	visit("/learn", "", person)
	visit("/no-such-page", "https://claude.ai/", person)
	visit("/learn", "", "Mozilla/5.0 (compatible; GPTBot/1.3; +https://openai.com/gptbot)")
	visit("/robots.txt", "", "Mozilla/5.0 (compatible; GPTBot/1.3; +https://openai.com/gptbot)")

	client.AssertDatabaseCount("search_arrivals", 2)
	client.AssertDatabaseHas("search_arrivals", db.Values{"source": "google", "visits": 2})
	client.AssertDatabaseHas("search_arrivals", db.Values{"source": "chatgpt", "visits": 1})
	client.AssertDatabaseCount("robot_visits", 1)
	client.AssertDatabaseHas("robot_visits", db.Values{"agent": "GPTBot", "visits": 2, "last_path": "/robots.txt"})

	owner := client.Create(factories.SuperAdmin)
	client.ActingAs(&owner).Get("/admin/search").AssertOK().
		AssertProp("arrivals.0.key", "google").AssertProp("arrivals.0.visits", 2).
		AssertProp("robot_visits.0.agent", "GPTBot").AssertProp("robot_visits.1.last_at", nil)
}

func TestBingIsToldOnceAboutEachChange(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://prostuti.test"}))
	ctx := client.Context()
	fake := httpclienttest.New(client).Respond("api.indexnow.org/*", httpclienttest.NewSequence(
		httpclienttest.Status(503), httpclienttest.Status(202), httpclienttest.Status(200), httpclienttest.Status(200),
	))
	client.Get("/indexnow.txt").AssertNotFound()
	if err := arrivals.AnnouncePages(ctx); err == nil {
		t.Error("a refusal is no error")
	}
	client.AssertDatabaseCount("announced_pages", 0)
	announce := func(sent int) {
		t.Helper()
		if err := arrivals.AnnouncePages(ctx); err != nil {
			t.Fatal(err)
		}
		fake.AssertSentCount(sent)
	}
	announce(2)
	key := strings.TrimSpace(client.Get("/indexnow.txt").AssertOK().Body)
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := string(r.Body)
		return len(key) == 32 && strings.Contains(body, key) && strings.Contains(body, `"host":"prostuti.test"`) &&
			strings.Contains(body, `"https://prostuti.test/indexnow.txt"`) && strings.Contains(body, `"https://prostuti.test/learn/ssc/ssc-science/ssc_phy/1"`)
	})
	announce(2)

	if _, err := db.Exec(ctx, `update questions set updated_at = ? where chapter_id = ? and status = ?`,
		time.Now().UTC().Add(time.Hour), chapterOf(t, client, "ssc_phy", 1).ID, models.Published); err != nil {
		t.Fatal(err)
	}
	if err := cache.Forget(ctx, "seo:chapters"); err != nil {
		t.Fatal(err)
	}
	announce(3)

	// A hidden page is told once more, so that Bing takes it out.
	owner := client.Create(factories.SuperAdmin)
	client.ActingAs(&owner).From("/admin/search").Post("/admin/search/overrides", url.Values{"address": {"/terms"}, "hidden": {"true"}}).AssertRedirectBackWithoutErrors()
	announce(4)
	announce(4)

	// Saving the rules keeps the key, and switching this off stops it.
	client.ActingAs(&owner).From("/admin/search").Put("/admin/search/rules", url.Values{"samples": {"10"}, "min_questions": {"1"}, "announce": {"false"}}).AssertRedirectBackWithoutErrors()
	client.Get("/indexnow.txt").AssertOK().AssertSee(key)
}
