// Package ai talks to the AI providers. Keys live only on the server.
package ai

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

var ErrNotConfigured = errors.New("no AI key is set on the server: add GROQ_API_KEY or GEMINI_API_KEY to .env")

type Client struct {
	GroqKey      string
	GroqModels   []string
	GeminiKey    string
	GeminiModels []string
}

type Request struct {
	Purpose     string
	UserID      *int64
	System      string
	Prompt      string
	Temperature float64
	Reasoning   string // low, medium or high, for models that think...
	Timeout     time.Duration
}

func (c *Client) Configured() bool {
	return c.GroqKey != "" || c.GeminiKey != ""
}

// JSON asks each configured model in turn until one returns JSON that decodes and passes check.
func (c *Client) JSON(ctx context.Context, req Request, check func(text string) error) (string, error) {
	if !c.Configured() {
		return "", ErrNotConfigured
	}
	if req.Timeout == 0 {
		req.Timeout = 60 * time.Second
	}

	var errs []error
	for _, call := range c.calls() {
		for try := 0; try < 3; try++ {
			started := date.Now(ctx)
			text, err := call.run(ctx, req)
			if err == nil && check != nil {
				err = check(text)
			}
			c.log(ctx, req, call, started, err)
			if err == nil {
				return text, nil
			}

			var limited *RateLimited
			if errors.As(err, &limited) && limited.Wait <= MaxWait && wait(ctx, limited.Wait+500*time.Millisecond) {
				continue
			}
			errs = append(errs, fmt.Errorf("%s %s: %w", call.provider, call.model, err))
			break
		}
		if ctx.Err() != nil {
			break
		}
	}

	return "", errors.Join(errs...)
}

// MaxWait is the longest the client waits for a rate limit to clear before trying the next model...
const MaxWait = 30 * time.Second

// RateLimited means the provider asked us to come back after Wait.
type RateLimited struct {
	Wait    time.Duration
	Message string
}

func (e *RateLimited) Error() string {
	return fmt.Sprintf("rate limited, retry in %s: %s", e.Wait.Round(time.Second), e.Message)
}

var retryIn = regexp.MustCompile(`try again in ([0-9.]+)(ms|s)`)

func rateLimit(res *httpclient.Response) error {
	wait := time.Duration(0)
	if seconds, err := strconv.ParseFloat(res.Header.Get("Retry-After"), 64); err == nil {
		wait = time.Duration(seconds * float64(time.Second))
	}
	if m := retryIn.FindStringSubmatch(res.Text()); m != nil {
		n, _ := strconv.ParseFloat(m[1], 64)
		if m[2] == "ms" {
			wait = time.Duration(n * float64(time.Millisecond))
		} else {
			wait = time.Duration(n * float64(time.Second))
		}
	}
	if wait == 0 {
		wait = MaxWait + time.Second
	}

	return &RateLimited{Wait: wait, Message: short(res.Text())}
}

func wait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

type call struct {
	provider string
	model    string
	run      func(context.Context, Request) (string, error)
}

func (c *Client) calls() []call {
	var calls []call
	if c.GroqKey != "" {
		for _, m := range c.GroqModels {
			calls = append(calls, call{"groq", m, func(ctx context.Context, req Request) (string, error) { return c.groq(ctx, m, req) }})
		}
	}
	if c.GeminiKey != "" {
		for _, m := range c.GeminiModels {
			calls = append(calls, call{"gemini", m, func(ctx context.Context, req Request) (string, error) { return c.gemini(ctx, m, req) }})
		}
	}

	return calls
}

func (c *Client) groq(ctx context.Context, model string, req Request) (string, error) {
	body := map[string]any{
		"model":           model,
		"temperature":     req.Temperature,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]string{
			{"role": "system", "content": req.System},
			{"role": "user", "content": req.Prompt},
		},
	}
	if req.Reasoning != "" && strings.HasPrefix(model, "openai/gpt-oss") {
		body["reasoning_effort"] = req.Reasoning
	}

	res, err := httpclient.Token(c.GroqKey).Timeout(req.Timeout).JSON(body).
		Post(ctx, "https://api.groq.com/openai/v1/chat/completions")
	if err != nil {
		return "", err
	}
	if res.Status == 429 {
		return "", rateLimit(res)
	}
	if res.Failed() {
		return "", fmt.Errorf("status %d: %s", res.Status, short(res.Text()))
	}

	type reply struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	out, err := res.JSON[reply]()
	if err != nil {
		return "", err
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", errors.New("empty answer")
	}

	return out.Choices[0].Message.Content, nil
}

func (c *Client) gemini(ctx context.Context, model string, req Request) (string, error) {
	config := map[string]any{"temperature": req.Temperature, "responseMimeType": "application/json"}
	body := map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": req.System}}},
		"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": req.Prompt}}}},
		"generationConfig":  config,
	}

	res, err := httpclient.Header("x-goog-api-key", c.GeminiKey).Timeout(min(req.Timeout, 45*time.Second)).JSON(body).
		Post(ctx, "https://generativelanguage.googleapis.com/v1beta/models/"+model+":generateContent")
	if err != nil {
		return "", err
	}
	if res.Failed() {
		return "", fmt.Errorf("status %d: %s", res.Status, short(res.Text()))
	}

	type reply struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	out, err := res.JSON[reply]()
	if err != nil {
		return "", err
	}

	var text strings.Builder
	for _, cand := range out.Candidates {
		for _, p := range cand.Content.Parts {
			if !p.Thought {
				text.WriteString(p.Text)
			}
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", errors.New("empty answer")
	}

	return text.String(), nil
}

func (c *Client) log(ctx context.Context, req Request, call call, started time.Time, err error) {
	entry := models.AIRequest{
		UserID:   req.UserID,
		Purpose:  req.Purpose,
		Provider: call.provider,
		Model:    call.model,
		OK:       err == nil,
		Millis:   int(date.Now(ctx).Sub(started).Milliseconds()),
	}
	if err != nil {
		msg := short(err.Error())
		entry.Error = &msg
	}

	_ = model.Create(ctx, &entry)
}

func short(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		return s[:400] + "…"
	}

	return s
}
