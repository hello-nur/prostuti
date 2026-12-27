package actions

import (
	"context"
	"strings"

	"app/settings"
)

// AIServiceTitles are the names people know the services by.
var AIServiceTitles = map[string]string{settings.Groq: "Groq", settings.Gemini: "Gemini", settings.Claude: "Claude"}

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
	saved := cfg.AIServices()
	for _, name := range settings.AIServiceNames {
		if s := saved.Get(name); s.On && s.OwnKeys {
			list = append(list, KeyService{Key: name, Name: AIServiceTitles[name], Free: s.Free, URL: s.KeyURL, StepsEn: s.StepsEn, StepsBn: s.StepsBn})
		}
	}

	return list, nil
}
