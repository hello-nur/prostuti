package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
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
		laraveltest.SeedOnce("catalog", "bank", "school"),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// WithGoogle sets up Google sign-in, which needs its keys from the environment.
var WithGoogle = laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "web-client", "GOOGLE_CLIENT_SECRET": "web-secret"})
