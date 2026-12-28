package services

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/ai"
	"app/settings"
)

type Services struct {
	// EnvAI holds the AI keys and models from .env; keys saved in Admin → AI services take their place...
	EnvAI       ai.Client
	AdminEmails []string
	DevLogin    bool
	GoogleReady bool
	GoogleID    string
	BackupDir   string
	// BooksDir holds textbooks for a day or two while the AI reads their chapters.
	BooksDir string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		EnvAI: ai.Client{
			GroqKey:      env.String("GROQ_API_KEY", ""),
			GroqModels:   list(env, "GROQ_MODELS", "openai/gpt-oss-120b", "qwen/qwen3.8-27b", "openai/gpt-oss-20b"),
			GroqVision:   list(env, "GROQ_VISION_MODELS", "qwen/qwen3.8-27b"),
			GeminiKey:    env.String("GEMINI_API_KEY", ""),
			GeminiModels: list(env, "GEMINI_MODELS", "gemini-flash-latest"),
			// The model that reads textbook pages handles many of them, so it is chosen apart from the one students use.
			GeminiReaders: list(env, "GEMINI_READING_MODELS", "gemini-flash-latest"),
		},
		AdminEmails: env.List("ADMIN_EMAILS"),
		DevLogin:    env.Bool("DEV_LOGIN", false) && env.String("APP_ENV", "production") == "local",
		GoogleReady: env.String("GOOGLE_CLIENT_ID", "") != "" && env.String("GOOGLE_CLIENT_SECRET", "") != "",
		GoogleID:    env.String("GOOGLE_CLIENT_ID", ""),
		BackupDir:   env.String("BACKUP_DIR", ""),
		BooksDir:    env.String("BOOKS_DIR", filepath.Join(os.TempDir(), "prostuti-books")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// AI returns the AI client for the site's own work, on the keys, models and monthly budget saved in the admin panel. It
// holds Claude or an added service, which may cost money, only for the parts of the site an admin chose it for.
func AI(ctx context.Context) (*ai.Client, error) {
	return AIForSite(ctx, ai.Parts, func(string, settings.AIService) bool { return false })
}

// AIForSite is AIFor with the services of the site's own work, and those an admin chose for some of these parts.
func AIForSite(ctx context.Context, parts []string, use func(name string, service settings.AIService) bool) (*ai.Client, error) {
	s, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	keptFor := map[string][]string{}
	client, err := AIFor(ctx, func(name string, service settings.AIService) bool {
		if service.On && settings.SiteWork(name) || use(name, service) {
			return true
		}
		for _, part := range parts {
			if service.On && slices.Contains(s.AIParts[part], name) {
				keptFor[name] = append(keptFor[name], part)
			}
		}
		return keptFor[name] != nil
	})
	if err != nil {
		return nil, err
	}
	client.KeptFor = keptFor

	return client, nil
}

// AIFor returns the AI client with only the site's keys of the services that use picks.
func AIFor(ctx context.Context, use func(name string, service settings.AIService) bool) (*ai.Client, error) {
	s, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	env := From(ctx).EnvAI
	client := &ai.Client{
		GroqKey:        cmp.Or(s.GroqKey, env.GroqKey),
		GroqModels:     or(s.GroqModels, env.GroqModels),
		GroqVision:     env.GroqVision,
		GeminiKey:      cmp.Or(s.GeminiKey, env.GeminiKey),
		GeminiModels:   or(s.GeminiModels, env.GeminiModels),
		GeminiReaders:  env.GeminiReaders,
		ClaudeKey:      s.ClaudeKey,
		ClaudeModel:    s.ClaudeModel,
		MonthlyTokens:  s.AIMonthlyTokens,
		MonthlyDollars: s.ClaudeMonthlyDollars,
		PerDay:         map[string]int{},
		Parts:          s.AIParts,
	}
	for _, a := range s.AddedAI {
		client.Added = append(client.Added, ai.Added{
			Provider: a.Key, Address: a.Address, Key: a.APIKey, NoKey: a.NoKey && a.Service.Free, Model: a.Model, MoreModels: a.MoreModels, Photos: a.Photos,
			Input: a.Input, Output: a.Output, MonthlyDollars: a.MonthlyDollars,
		})
	}
	for _, service := range s.AllAI() {
		client.PerDay[service.Key] = service.PerDay
		if !use(service.Key, service.AIService) {
			client.SetKey(service.Key, "")
		}
	}

	return client, nil
}

func or(list, fallback []string) []string {
	if len(list) > 0 {
		return list
	}

	return fallback
}

func list(env *config.Env, name string, fallback ...string) []string {
	if values := env.List(name); len(values) > 0 {
		return values
	}

	return fallback
}
