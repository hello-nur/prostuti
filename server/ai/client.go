// Package ai talks to the AI providers. Keys live only on the server.
package ai

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrNotConfigured = errors.New("no AI key is set: add a Groq or Gemini key in Admin → Settings (or GROQ_API_KEY / GEMINI_API_KEY in .env)")
	ErrBudget        = errors.New("this month's AI budget is used up: raise it in Admin → Settings")
)

type Client struct {
	GroqKey    string
	GroqModels []string
	// GroqVision are the Groq models that read photos; Groq's other models are skipped for requests with images.
	GroqVision   []string
	GeminiKey    string
	GeminiModels []string
	// GeminiReaders are the Gemini models that read textbook pages.
	GeminiReaders []string
	// MonthlyTokens caps the tokens all AI calls may use in a calendar month; 0 means no cap...
	MonthlyTokens int
	// OwnKey means the keys are a student's own: their calls skip the site's monthly budget and are logged
	// without tokens, so they never count as the site's AI cost.
	OwnKey bool
}

type Request struct {
	Purpose     string
	UserID      *int64
	BatchID     *int64
	System      string
	Prompt      string
	Temperature float64
	Reasoning   string // low, medium or high, for models that think...
	// Prefer is the provider to ask first when both have a key, so one can check what the other wrote.
	Prefer string
	// Only keeps to the Prefer provider when it has a key, so big jobs never move to a dearer one by themselves.
	Only bool
	// Careful is for work done ahead of time, where quality matters more than speed: it uses only each provider's best
	// model, and waits for a rate limit to clear instead of moving to a weaker one.
	Careful bool
	// MaxTokens is the longest answer, its thinking included. Groq cuts long answers short unless it is set.
	MaxTokens int
	Timeout   time.Duration
	// Images are photos sent with the prompt, such as a handwritten answer, in the order the prompt names them.
	Images []Image
}

// Image is one photo for a model that reads images, or for Gemini also some pages of a PDF.
type Image struct {
	MIME string
	Data []byte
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
	if !c.OwnKey {
		if over, err := c.OverBudget(ctx); err != nil || over {
			return "", cmp.Or(err, ErrBudget)
		}
	}

	var errs []error
	longest := MaxWait
	calls := preferred(c.calls(len(req.Images) > 0), req.Prefer)
	if req.Only && len(calls) > 0 && calls[0].provider == req.Prefer {
		calls = slices.DeleteFunc(calls, func(c call) bool { return c.provider != req.Prefer })
	}
	if req.Careful {
		longest, calls = carefulWait, best(calls)
	}
	for _, call := range calls {
		for try := 0; try < 3; try++ {
			started := date.Now(ctx)
			text, tokens, err := call.run(ctx, req)
			if err == nil && check != nil {
				err = check(text)
			}
			c.log(ctx, req, call, started, tokens, err)
			if err == nil {
				return text, nil
			}

			var limited *RateLimited
			if errors.As(err, &limited) && limited.Wait <= longest && wait(ctx, limited.Wait+500*time.Millisecond) {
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

// OverBudget reports whether this month's AI calls have used the monthly token cap.
func (c *Client) OverBudget(ctx context.Context) (bool, error) {
	if c.MonthlyTokens <= 0 {
		return false, nil
	}

	used, err := MonthTokens(ctx)
	if err != nil {
		return false, err
	}

	return used >= c.MonthlyTokens, nil
}

// MonthTokens returns the tokens all AI calls used since the start of this month.
func MonthTokens(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	used, err := model.Query[models.AIRequest]().WhereGe("created_at", start).Sum[*int64](ctx, "tokens")
	if err != nil || used == nil {
		return 0, err
	}

	return int(*used), nil
}

// MaxWait is the longest the client waits for a rate limit to clear before trying the next model...
const MaxWait = 30 * time.Second

// ...and carefulWait is the longest for work that is not in a hurry: enough for a limit counted by the minute.
const carefulWait = 70 * time.Second

// RateLimited means the provider asked us to come back after Wait.
type RateLimited struct {
	Wait    time.Duration
	Message string
}

func (e *RateLimited) Error() string {
	return fmt.Sprintf("rate limited, retry in %s: %s", e.Wait.Round(time.Second), e.Message)
}

var retryIn = regexp.MustCompile(`(?:try again|retry) in ([0-9.]+)(ms|s)`)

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
	run      func(context.Context, Request) (string, int, error)
}

func (c *Client) calls(images bool) []call {
	var calls []call
	groq := c.GroqModels
	if images {
		groq = c.GroqVision
	}
	if c.GroqKey != "" {
		for _, m := range groq {
			calls = append(calls, call{"groq", m, func(ctx context.Context, req Request) (string, int, error) { return c.groq(ctx, m, req) }})
		}
	}
	if c.GeminiKey != "" {
		for _, m := range c.GeminiModels {
			calls = append(calls, call{"gemini", m, func(ctx context.Context, req Request) (string, int, error) { return c.gemini(ctx, m, req) }})
		}
	}

	return calls
}

// preferred moves the calls of one provider to the front, keeping each provider's own order.
func preferred(calls []call, provider string) []call {
	slices.SortStableFunc(calls, func(a, b call) int {
		switch {
		case a.provider == b.provider:
			return 0
		case a.provider == provider:
			return -1
		case b.provider == provider:
			return 1
		}
		return 0
	})

	return calls
}

// best keeps the first model of each provider.
func best(calls []call) []call {
	seen := map[string]bool{}

	return slices.DeleteFunc(calls, func(c call) bool {
		again := seen[c.provider]
		seen[c.provider] = true
		return again
	})
}

func (c *Client) groq(ctx context.Context, model string, req Request) (string, int, error) {
	var user any = req.Prompt
	if len(req.Images) > 0 {
		parts := []map[string]any{{"type": "text", "text": req.Prompt}}
		for _, img := range req.Images {
			parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{
				"url": "data:" + img.MIME + ";base64," + base64.StdEncoding.EncodeToString(img.Data),
			}})
		}
		user = parts
	}
	body := map[string]any{
		"model":           model,
		"temperature":     req.Temperature,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]any{
			{"role": "system", "content": req.System},
			{"role": "user", "content": user},
		},
	}
	if req.Reasoning != "" && strings.HasPrefix(model, "openai/gpt-oss") {
		body["reasoning_effort"] = req.Reasoning
	}
	if req.MaxTokens > 0 {
		body["max_completion_tokens"] = req.MaxTokens
	}

	res, err := httpclient.Token(c.GroqKey).Timeout(req.Timeout).JSON(body).
		Post(ctx, "https://api.groq.com/openai/v1/chat/completions")
	if err != nil {
		return "", 0, err
	}
	if res.Status == 429 {
		return "", 0, rateLimit(res)
	}
	if text, ok := rejectedJSON(res); ok {
		return text, 0, nil
	}
	if res.Failed() {
		return "", 0, failure(res)
	}

	type reply struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}
	out, err := res.JSON[reply]()
	if err != nil {
		return "", 0, err
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", out.Usage.TotalTokens, errors.New("empty answer")
	}

	return out.Choices[0].Message.Content, out.Usage.TotalTokens, nil
}

func (c *Client) gemini(ctx context.Context, model string, req Request) (string, int, error) {
	config := map[string]any{"temperature": req.Temperature, "responseMimeType": "application/json"}
	body := map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": req.System}}},
		"contents":          []map[string]any{{"role": "user", "parts": geminiParts(req)}},
		"generationConfig":  config,
	}

	timeout := min(req.Timeout, 45*time.Second)
	if req.Careful {
		timeout = req.Timeout
	}
	res, err := httpclient.Header("x-goog-api-key", c.GeminiKey).Timeout(timeout).JSON(body).
		Post(ctx, "https://generativelanguage.googleapis.com/v1beta/models/"+model+":generateContent")
	if err != nil {
		return "", 0, err
	}
	if res.Status == 429 && req.Careful {
		return "", 0, rateLimit(res)
	}
	if res.Failed() {
		return "", 0, failure(res)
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
		UsageMetadata struct {
			TotalTokenCount int `json:"totalTokenCount"`
		} `json:"usageMetadata"`
	}
	out, err := res.JSON[reply]()
	if err != nil {
		return "", 0, err
	}
	tokens := out.UsageMetadata.TotalTokenCount

	var text strings.Builder
	for _, cand := range out.Candidates {
		for _, p := range cand.Content.Parts {
			if !p.Thought {
				text.WriteString(p.Text)
			}
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", tokens, errors.New("empty answer")
	}

	return text.String(), tokens, nil
}

// geminiParts is the prompt followed by its photos.
func geminiParts(req Request) []map[string]any {
	parts := []map[string]any{{"text": req.Prompt}}
	for _, img := range req.Images {
		parts = append(parts, map[string]any{"inline_data": map[string]string{
			"mime_type": img.MIME, "data": base64.StdEncoding.EncodeToString(img.Data),
		}})
	}

	return parts
}

func (c *Client) log(ctx context.Context, req Request, call call, started time.Time, tokens int, err error) {
	entry := models.AIRequest{
		UserID:    req.UserID,
		AIBatchID: req.BatchID,
		Purpose:   req.Purpose,
		Provider:  call.provider,
		Model:     call.model,
		OK:        err == nil,
		Millis:    int(date.Now(ctx).Sub(started).Milliseconds()),
		Tokens:    tokens,
	}
	if c.OwnKey {
		entry.Purpose, entry.Tokens = req.Purpose+"_own_key", 0
	}
	if err != nil {
		msg := short(err.Error())
		entry.Error = &msg
	}

	_ = model.Create(ctx, &entry)
}

// rejectedJSON returns the answer Groq refused because its own JSON check failed: the caller's check is more forgiving...
func rejectedJSON(res *httpclient.Response) (string, bool) {
	if res.Status != 400 {
		return "", false
	}

	var body struct {
		Error struct {
			Code             string `json:"code"`
			FailedGeneration string `json:"failed_generation"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(res.Text()), &body) != nil || body.Error.Code != "json_validate_failed" {
		return "", false
	}

	return body.Error.FailedGeneration, strings.TrimSpace(body.Error.FailedGeneration) != ""
}

// failure describes a failed reply by the provider's own message, when it gives one.
func failure(res *httpclient.Response) error {
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(res.Text()), &body) == nil && body.Error.Message != "" {
		return fmt.Errorf("status %d: %s", res.Status, short(body.Error.Message))
	}

	return fmt.Errorf("status %d: %s", res.Status, short(res.Text()))
}

func short(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		return s[:400] + "…"
	}

	return s
}
