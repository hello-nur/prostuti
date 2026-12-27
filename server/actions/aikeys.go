package actions

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"app/settings"
)

// CleanAIKey takes out what copying a key can add to it: spaces, line breaks, invisible characters and quotes.
func CleanAIKey(key string) string {
	return strings.Trim(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || !unicode.IsGraphic(r) {
			return -1
		}

		return r
	}, key), "\"'`“”‘’")
}

// AIKeyProblem says why text cannot be a key of the service, or "". A key from another website would only fail later, with
// a confusing error.
func AIKeyProblem(service, key string) string {
	groq, claude := strings.HasPrefix(key, "gsk_"), strings.HasPrefix(key, "sk-ant-")
	switch {
	case service == settings.Groq && !groq:
		return "This is not a Groq key. A Groq key starts with gsk_."
	// The sign-in token of a Claude plan. Anthropic lets only its own apps use it.
	case service == settings.Claude && strings.HasPrefix(key, "sk-ant-oat"):
		return "This is the sign-in of a Claude plan, which Anthropic does not allow here. Make an API key instead."
	case service == settings.Claude && !claude:
		return "This is not a Claude key. A Claude key starts with sk-ant-."
	case service == settings.Gemini && (groq || claude || len(key) < 20):
		return "This is not a Gemini key. Copy it again from Google AI Studio."
	// An added service: its keys can look like anything but the keys of these two.
	case !slices.Contains(settings.AIServiceNames, service) && (groq || claude || len(key) < 8):
		return "This is a key of another service, or not a whole key. Copy it again."
	}

	return ""
}

// KeyService is a service a student can add a key of their own for, with how to get one.
type KeyService struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Free    bool   `json:"free"`
	URL     string `json:"url"`
	StepsEn string `json:"steps_en"`
	StepsBn string `json:"steps_bn"`
}

// KeyServices are the services that are on and take students' own keys. There are none while AI is off for students.
func KeyServices(ctx context.Context) ([]KeyService, error) {
	list := []KeyService{}
	cfg, err := settings.Get(ctx)
	if err != nil || !cfg.StudentAI {
		return list, err
	}
	for _, s := range cfg.AllAI() {
		if s.On && s.OwnKeys {
			list = append(list, KeyService{Key: s.Key, Name: s.Title, Free: s.Free, URL: s.KeyURL, StepsEn: s.StepsEn, StepsBn: s.StepsBn})
		}
	}

	return list, nil
}
