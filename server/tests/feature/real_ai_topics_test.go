package feature_test

import (
	"os"
	"testing"
	"time"

	"go.laravel.com/httpclient"

	"app/tests"
)

// TestRealAIBrowses prints what Groq's browser search returns, so the reader of its answers can be written for it.
func TestRealAIBrowses(t *testing.T) {
	groq := os.Getenv("REAL_GROQ_KEY")
	if groq == "" {
		t.Skip("set REAL_GROQ_KEY to run against the real AI")
	}
	client := tests.New(t)
	for _, model := range []string{"openai/gpt-oss-120b", "openai/gpt-oss-20b"} {
		started := time.Now()
		res, err := httpclient.Token(groq).Timeout(3*time.Minute).JSON(map[string]any{
			"model": model, "temperature": 0, "reasoning_effort": "low", "max_completion_tokens": 3000,
			"tools": []map[string]string{{"type": "browser_search"}}, "tool_choice": "required",
			"messages": []map[string]string{{"role": "user", "content": `Search the web for past SSC board multiple-choice questions of Bangladesh, subject "বাংলা ২য় পত্র", chapter "ভাষা ও বাংলা ভাষা" (for example: এসএসসি বাংলা ২য় পত্র ঢাকা বোর্ড ২০২৪ বহুনির্বাচনি). Open at most 2 pages.
List the topics of this chapter that the boards asked. A topic is a few words of your own, never the question's wording. Only list a board and year that a page you opened shows for it.
Answer with JSON only: {"topics": [{"topic": "...", "board": "Dhaka", "year": 2024, "url": "page address"}]}`}},
		}).Post(client.Context(), "https://api.groq.com/openai/v1/chat/completions")
		if err != nil {
			t.Logf("%s failed: %v", model, err)
			continue
		}
		body := []rune(res.Text())
		t.Logf("%s status %d in %s, %d runes\nHEAD %s\nTAIL %s", model, res.Status, time.Since(started), len(body), string(body[:min(len(body), 9000)]), string(body[max(0, len(body)-5000):]))
	}
}
