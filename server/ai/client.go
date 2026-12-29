// Package ai talks to the AI providers. Keys live only on the server.
package ai

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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
	ErrNotConfigured = errors.New("no AI key is set: add one in Admin → AI services (or GROQ_API_KEY / GEMINI_API_KEY in .env)")
	ErrBudget        = errors.New("this month's AI budget is used up: raise it in Admin → AI services")
	ErrDailyLimit    = errors.New("you have used today's AI limit: try again tomorrow, or practise the question bank")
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
	ClaudeKey     string
	ClaudeModel   string
	// MonthlyTokens caps the tokens all Groq and Gemini calls may use in a calendar month; 0 means no cap. Claude is paid
	// by the request, so it has a cap in US dollars instead, where 0 means it may spend nothing. So has an added service
	// with prices.
	MonthlyTokens  int
	MonthlyDollars float64
	// TextOnly keeps photos and voice off the site's keys; keys in Own still take them.
	TextOnly bool
	// PerDay is how many requests a person may send to each provider in 24 hours; 0 or none means no limit.
	PerDay map[string]int
	// Added are the services an admin added; one without a key is left out.
	Added []Added
	// Own names the providers whose key is the student's own: their calls skip the site's budgets and daily limits and are
	// logged without tokens or cost, so they never count as the site's AI cost.
	Own map[string]bool
	// Parts are the services an admin chose for parts of the site, the first one asked first. A part without a choice asks
	// whichever service the client has.
	Parts map[string][]string
	// KeptFor names the providers the client holds only for some parts. No other work may use them.
	KeptFor map[string][]string
}

type Request struct {
	Purpose string
	// Part is the part of the site that asks, when Purpose does not say it.
	Part        string
	UserID      *int64
	BatchID     *int64
	System      string
	Prompt      string
	Temperature float64
	Reasoning   string // none (photo reading only), low, medium or high, for models that think...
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
	// History is the conversation before Prompt, sent as real turns so the model can refer back to it.
	History []Turn
	// Text asks for plain text instead of JSON, for answers that people read as they are.
	Text bool
	// Schema is the JSON Schema of the answer. Models that can are held to it, so no field is missing or misspelt.
	Schema map[string]any
	// OnText receives a Text answer piece by piece while the model writes it. An empty piece means an attempt broke off and
	// the answer starts again.
	OnText func(piece string)
	// Images are photos sent with the prompt, such as a handwritten answer, in the order the prompt names them.
	Images []Image
	// by receives the maker of the model that answered.
	by *string
	// not is a maker whose models must not answer, because one did so before.
	not string
	// byMaker lets Careful go on to another maker's model of the same service.
	byMaker bool
	// browse lets the model search the web first, and receives the pages it found and those it opened.
	browse func(steps []browserTool, tokens int)
}

// Image is one photo for a model that reads images, or for Gemini also some pages of a PDF.
type Image struct {
	MIME string
	Data []byte
}

// SetKey changes the key of one provider; an empty key leaves the provider out, also one that needs no key.
func (c *Client) SetKey(provider, key string) {
	switch provider {
	case "groq":
		c.GroqKey = key
	case "gemini":
		c.GeminiKey = key
	case claude:
		c.ClaudeKey = key
	}
	for i := range c.Added {
		if c.Added[i].Provider == provider {
			c.Added[i].Key = key
			c.Added[i].NoKey = c.Added[i].NoKey && key != ""
		}
	}
}

// Configured reports whether the client has a key for any work; Can says it for one part of the site.
func (c *Client) Configured() bool {
	return c.GroqKey != "" || c.GeminiKey != "" || c.ClaudeKey != "" && !c.kept(claude) ||
		slices.ContainsFunc(c.Added, func(a Added) bool { return a.ready() && !c.kept(a.Provider) })
}

// ReadsPhotos reports whether one of the client's models can look at a picture.
func (c *Client) ReadsPhotos() bool {
	return len(c.calls(true)) > 0
}

// Hears reports whether the client may turn speech into text, which only Groq does.
func (c *Client) Hears() bool {
	return c.GroqKey != "" && (!c.TextOnly || c.Own["groq"])
}

// Browses reports whether one of the site's models can search the web.
func (c *Client) Browses() bool {
	return slices.ContainsFunc(c.calls(false), browses)
}

func browses(c call) bool {
	return c.provider == "groq" && strings.HasPrefix(c.model, "openai/gpt-oss")
}

// JSON asks the configured models until one returns an answer that passes check: JSON, or plain text when the request says so.
func (c *Client) JSON(ctx context.Context, req Request, check func(text string) error) (string, error) {
	routed, chosen := c.route(cmp.Or(req.Part, partOf[req.Purpose]), len(req.Images) > 0)
	if chosen {
		// The admin's choice takes the place of the one written in the code.
		req.Prefer, req.Only = "", false
	}
	if req.not != "" {
		routed = slices.DeleteFunc(routed, func(one call) bool { return Maker(one.provider, one.model) == req.not })
	}
	if len(routed) == 0 {
		return "", ErrNotConfigured
	}
	if req.Timeout == 0 {
		req.Timeout = 60 * time.Second
	}
	calls, err := c.within(ctx, routed, req.UserID)
	if err != nil {
		return "", err
	}

	if req.Prefer != "" {
		calls = preferred(calls, req.Prefer)
	}
	if req.browse != nil {
		calls = slices.DeleteFunc(calls, func(c call) bool { return !browses(c) })
		if len(calls) == 0 {
			return "", ErrNoBrowser
		}
	}
	if len(calls) == 0 {
		return "", ErrNotConfigured
	}
	if req.Only && calls[0].provider == req.Prefer {
		calls = slices.DeleteFunc(calls, func(c call) bool { return c.provider != req.Prefer })
	}
	if req.Careful {
		return c.careful(ctx, req, best(calls, req.byMaker), check)
	}

	return c.quick(ctx, req, calls, check)
}

// careful keeps to the calls given and waits out their rate limits.
func (c *Client) careful(ctx context.Context, req Request, calls []call, check func(string) error) (string, error) {
	var errs []error
	for _, call := range calls {
		tries := 3
		if call.backup {
			tries = 1
		}
		for try := range tries {
			text, err := c.try(ctx, req, call, check)
			if err == nil {
				return text, nil
			}
			var limited *RateLimited
			if try < tries-1 && errors.As(err, &limited) && limited.Wait <= carefulWait && wait(ctx, limited.Wait+limitMargin) {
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

// quick is for someone who is waiting. Each model has a rate limit of its own, so when one is busy the next is asked at
// once; only when all of them are busy does it wait, for the one that is free soonest.
func (c *Client) quick(ctx context.Context, req Request, calls []call, check func(string) error) (string, error) {
	var errs []error
	for round := 0; round < 3 && len(calls) > 0; round++ {
		var busy []call
		soonest := time.Duration(0)
		for i := 0; i < len(calls); i++ {
			text, err := c.try(ctx, req, calls[i], check)
			if err == nil {
				return text, nil
			}
			if ctx.Err() != nil {
				return "", errors.Join(append(errs, err)...)
			}
			var limited *RateLimited
			if !errors.As(err, &limited) || limited.Wait > MaxWait {
				errs = append(errs, fmt.Errorf("%s %s: %w", calls[i].provider, calls[i].model, err))
				continue
			}
			if soonest == 0 || limited.Wait < soonest {
				soonest = limited.Wait
				busy = append([]call{calls[i]}, busy...)
			} else {
				busy = append(busy, calls[i])
			}
			errs = append(errs, fmt.Errorf("%s %s: %w", calls[i].provider, calls[i].model, err))
			// A moment's wait for a better model beats a weaker one.
			if limited.Wait <= shortWait {
				break
			}
		}
		if len(busy) == 0 || !wait(ctx, soonest+limitMargin) {
			break
		}
		if soonest > shortWait {
			calls = busy
		}
	}

	return "", errors.Join(errs...)
}

func (c *Client) try(ctx context.Context, req Request, call call, check func(string) error) (string, error) {
	started := date.Now(ctx)
	sent := false
	if on := req.OnText; on != nil {
		req.OnText = func(piece string) {
			sent = sent || piece != ""
			on(piece)
		}
	}
	text, used, err := call.run(ctx, req)
	if err == nil && check != nil {
		err = check(text)
	}
	c.log(ctx, req, call, started, used, err)
	if err == nil && req.by != nil {
		*req.by = Maker(call.provider, call.model)
	}
	if err != nil && sent {
		req.OnText("")
	}

	return text, err
}

// MaxWait is the longest the client waits for a rate limit to clear before trying the next model...
const MaxWait = 30 * time.Second

// shortWait is worth waiting for the same model rather than asking a weaker one, and limitMargin is added to every wait
// because a request sent the moment a limit clears is often refused again.
const (
	shortWait   = 3 * time.Second
	limitMargin = 300 * time.Millisecond
)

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

// Unavailable means the provider's own servers could not answer, such as when too many people use a model.
type Unavailable struct {
	Status  int
	Message string
}

func (e *Unavailable) Error() string {
	return fmt.Sprintf("status %d: %s", e.Status, e.Message)
}

// Busy reports whether the same request may well be answered later: a service was over a limit or did not work.
func Busy(err error) bool {
	var limited *RateLimited
	var down *Unavailable

	return errors.As(err, &limited) || errors.As(err, &down)
}

// Down reports whether a service did not work or took too long, which only its owner can change.
func Down(err error) bool {
	var down *Unavailable

	return errors.As(err, &down) || errors.Is(err, context.DeadlineExceeded)
}

var retryIn = regexp.MustCompile(`(?:try again|retry) in (?:([0-9.]+)ms|(?:([0-9]+)h)?(?:([0-9]+)m)?(?:([0-9.]+)s)?)`)

func rateLimit(res *httpclient.Response) error {
	// This request is over the limit by itself, so waiting would not help.
	if strings.Contains(res.Text(), "Request too large") {
		return failure(res)
	}
	wait := time.Duration(0)
	if seconds, err := strconv.ParseFloat(res.Header.Get("Retry-After"), 64); err == nil {
		wait = time.Duration(seconds * float64(time.Second))
	}
	if m := retryIn.FindStringSubmatch(res.Text()); m != nil {
		thousandths, _ := strconv.ParseFloat(m[1], 64)
		hours, _ := strconv.Atoi(m[2])
		minutes, _ := strconv.Atoi(m[3])
		seconds, _ := strconv.ParseFloat(m[4], 64)
		wait = time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute +
			time.Duration(seconds*float64(time.Second)) + time.Duration(thousandths*float64(time.Millisecond))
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
	// backup says that the same added service has another model to ask when this one fails.
	backup bool
	run    func(context.Context, Request) (string, usage, error)
}

// usage is what one request took: its tokens and, for a paid service, its price in millionths of a US dollar.
type usage struct {
	tokens int
	micros int64
}

// counted is a run that only knows its tokens.
func counted(run func(context.Context, string, Request) (string, int, error), model string) func(context.Context, Request) (string, usage, error) {
	return func(ctx context.Context, req Request) (string, usage, error) {
		text, tokens, err := run(ctx, model, req)
		return text, usage{tokens: tokens}, err
	}
}

// calls lists the models to ask, the first one first. Claude and the added services lead because only people who were
// given them, or who have a key of their own for them, have them.
func (c *Client) calls(images bool) []call {
	var calls []call
	if c.ClaudeKey != "" {
		calls = append(calls, call{provider: claude, model: c.ClaudeModel, run: func(ctx context.Context, req Request) (string, usage, error) { return c.claude(ctx, req) }})
	}
	for _, a := range c.Added {
		if a.ready() && (a.Photos || !images) {
			models := append([]string{a.Model}, a.MoreModels...)
			for i, model := range models {
				one := a
				one.Model, one.backup = model, i < len(models)-1
				calls = append(calls, call{provider: a.Provider, model: model, backup: one.backup, run: one.ask})
			}
		}
	}
	groq := c.GroqModels
	if images {
		groq = c.GroqVision
	}
	if c.GroqKey != "" {
		for _, m := range groq {
			calls = append(calls, call{provider: "groq", model: m, run: counted(c.groq, m)})
		}
	}
	if c.GeminiKey != "" {
		for _, m := range c.GeminiModels {
			calls = append(calls, call{provider: "gemini", model: m, run: counted(c.gemini, m)})
		}
	}
	if images && c.TextOnly {
		calls = slices.DeleteFunc(calls, func(one call) bool { return !c.Own[one.provider] })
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

// best keeps the first model of each provider, and all the models an admin listed for an added service: many free ones are
// often busy. With byMaker it keeps the first model of every maker at each provider.
func best(calls []call, byMaker bool) []call {
	seen := map[string]bool{}

	return slices.DeleteFunc(calls, func(c call) bool {
		of := c.provider
		if byMaker {
			of += " " + Maker(c.provider, c.model)
		}
		again := seen[of]
		seen[of] = !c.backup
		return again
	})
}

func (c *Client) groq(ctx context.Context, model string, req Request) (string, int, error) {
	body := map[string]any{
		"model":       model,
		"temperature": req.Temperature,
		"messages":    chatMessages(req.System, req),
	}
	capable := strings.HasPrefix(model, "openai/gpt-oss") || strings.HasPrefix(model, "qwen/qwen3.")
	switch {
	case req.Text:
	case req.browse != nil:
		// Browsing cannot be combined with a JSON format, so the prompt alone asks for one.
		body["tools"], body["tool_choice"] = []map[string]string{{"type": "browser_search"}}, "required"
	case req.Schema != nil && capable:
		body["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{
			"name": "answer", "strict": true, "schema": req.Schema,
		}}
	default:
		body["response_format"] = map[string]string{"type": "json_object"}
	}
	if req.Reasoning != "" && capable {
		body["reasoning_effort"] = req.Reasoning
		// Writing a batch, the small model often thinks until no room is left for its answer. Checking needs the thinking.
		if model == "openai/gpt-oss-20b" && req.Purpose == "write" {
			body["reasoning_effort"] = "low"
		}
	}
	if req.Text && strings.HasPrefix(model, "qwen/") {
		// Without this, Qwen puts its thinking in the answer.
		body["reasoning_format"] = "hidden"
	}
	if req.MaxTokens > 0 {
		body["max_completion_tokens"] = req.MaxTokens
	}

	if req.Text && req.OnText != nil {
		text, tokens, err := chatStream(ctx, httpclient.Token(c.GroqKey).Timeout(req.Timeout), "https://api.groq.com/openai/v1/chat/completions", body, req, groqFailure)
		return text, tokens.Total, err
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
				Content       string        `json:"content"`
				ExecutedTools []browserTool `json:"executed_tools"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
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

	text := out.Choices[0].Message.Content
	if req.browse != nil {
		req.browse(out.Choices[0].Message.ExecutedTools, out.Usage.TotalTokens)
	}
	if req.Text && out.Choices[0].FinishReason == "length" {
		text += CutOff
	}

	return text, out.Usage.TotalTokens, nil
}

// CutOff ends a text answer that reached its longest length before it was finished.
const CutOff = "…"

func groqFailure(res *httpclient.Response) error {
	if res.Status == 429 {
		return rateLimit(res)
	}

	return failure(res)
}

// chatStream passes an answer in OpenAI's format on while the model writes it.
func chatStream(ctx context.Context, client *httpclient.Client, url string, body map[string]any, req Request, failed func(*httpclient.Response) error) (string, chatTokens, error) {
	var tokens chatTokens
	body["stream"] = true
	res, err := client.JSON(body).Stream(ctx, http.MethodPost, url)
	if err != nil {
		return "", tokens, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		return "", tokens, failed(&httpclient.Response{Status: res.StatusCode, Header: res.Header, Body: data})
	}

	type chunk struct {
		Choices []struct {
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage chatTokens `json:"usage"`
		Groq  struct {
			Usage chatTokens `json:"usage"`
		} `json:"x_groq"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	var text strings.Builder
	for event, err := range httpclient.Events(res.Body) {
		if err != nil {
			return "", tokens, err
		}
		if event.Data == "[DONE]" {
			break
		}
		part, err := event.JSON[chunk]()
		if err != nil {
			continue
		}
		if part.Error.Message != "" {
			return "", tokens, errors.New(short(part.Error.Message))
		}
		for _, t := range []chatTokens{part.Usage, part.Groq.Usage} {
			if t.Total > tokens.Total {
				tokens = t
			}
		}
		if len(part.Choices) == 0 {
			continue
		}
		piece := part.Choices[0].Delta.Content
		if part.Choices[0].FinishReason == "length" {
			piece += CutOff
		}
		if piece != "" {
			text.WriteString(piece)
			req.OnText(piece)
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", tokens, errors.New("empty answer")
	}

	return text.String(), tokens, nil
}

func (c *Client) gemini(ctx context.Context, model string, req Request) (string, int, error) {
	config := map[string]any{"temperature": req.Temperature}
	if !req.Text {
		config["responseMimeType"] = "application/json"
	}
	if (req.Reasoning == "low" || req.Reasoning == "none") && thinksByLevel.MatchString(model) {
		// Flash models think at length by default, which is slow.
		config["thinkingConfig"] = map[string]string{"thinkingLevel": "low"}
	}
	var contents []map[string]any
	for _, turn := range req.History {
		role := "user"
		if turn.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{"role": role, "parts": []map[string]any{{"text": turn.Content}}})
	}
	body := map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": req.System}}},
		"contents":          append(contents, map[string]any{"role": "user", "parts": geminiParts(req)}),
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

	if req.OnText != nil {
		req.OnText(text.String())
	}

	return text.String(), tokens, nil
}

// thinksByLevel matches the Gemini models whose thinking is set by a level.
var thinksByLevel = regexp.MustCompile(`^gemini-(3|4|flash-latest|flash-lite-latest)`)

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

func (c *Client) log(ctx context.Context, req Request, call call, started time.Time, used usage, err error) {
	entry := models.AIRequest{
		UserID:    req.UserID,
		AIBatchID: req.BatchID,
		Purpose:   req.Purpose,
		Provider:  call.provider,
		Model:     call.model,
		OK:        err == nil,
		Millis:    int(date.Now(ctx).Sub(started).Milliseconds()),
		Tokens:    used.tokens,
		Micros:    used.micros,
	}
	if c.Own[call.provider] {
		entry.Purpose, entry.Tokens, entry.Micros = req.Purpose+ownKey, 0, 0
	}
	if err != nil {
		msg := short(err.Error())
		entry.Error = &msg
	}

	// A request whose time ran out was still paid for, so it counts.
	_ = model.Create(context.WithoutCancel(ctx), &entry)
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
	message := short(res.Text())
	if json.Unmarshal([]byte(res.Text()), &body) == nil && body.Error.Message != "" {
		message = short(body.Error.Message)
	}
	if res.Status >= 500 {
		return &Unavailable{Status: res.Status, Message: message}
	}

	return fmt.Errorf("status %d: %s", res.Status, message)
}

func short(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		return s[:400] + "…"
	}

	return s
}
