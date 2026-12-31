package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/jobs"
	"app/links"
	"app/settings"
)

// New starts the app as an install that saved its settings before two-factor became the default for staff, so tests can
// open the admin panel without an authenticator code. Fresh starts a brand-new install instead.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	client := Fresh(t, with...)
	saved := settings.Defaults()
	saved.StaffTwoFactor = false
	// The AI looks up board papers only in the tests about that.
	saved.AskedPapersPerDay = 0
	// Students may send photos and voice on the site's keys, except in the tests about free AI.
	saved.AITextOnly = false
	// The chapters in the tests have few questions.
	saved.Search.MinQuestions = 1
	if err := settings.Save(client.Context(), saved, nil); err != nil {
		t.Fatal(err)
	}

	return client
}

// Fresh starts the app as a new install with the default settings.
func Fresh(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"ADMIN_EMAILS":         "owner@prostuti.test",
			"GROQ_API_KEY":         "test-groq-key",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("catalog", "bank", "school", "versions", "reading", "book_chapters", "templates", "ielts"),
	}, with...)

	jobs.SetWriters = 1
	links.Plain = true

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// WithGoogle sets up Google sign-in, which needs its keys from the environment.
var WithGoogle = laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "web-client", "GOOGLE_CLIENT_SECRET": "web-secret"})
