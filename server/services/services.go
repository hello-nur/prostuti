package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/ai"
)

type Services struct {
	AI          *ai.Client
	AdminEmails []string
	DevLogin    bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AI: &ai.Client{
			GroqKey:      env.String("GROQ_API_KEY", ""),
			GroqModels:   list(env, "GROQ_MODELS", "openai/gpt-oss-120b", "llama-3.3-70b-versatile"),
			GeminiKey:    env.String("GEMINI_API_KEY", ""),
			GeminiModels: list(env, "GEMINI_MODELS", "gemini-flash-latest"),
		},
		AdminEmails: env.List("ADMIN_EMAILS"),
		DevLogin:    env.Bool("DEV_LOGIN", false) && env.String("APP_ENV", "production") == "local",
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func list(env *config.Env, name string, fallback ...string) []string {
	if values := env.List(name); len(values) > 0 {
		return values
	}

	return fallback
}
