package ai

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"go.laravel.com/httpclient"
)

const claude = "claude"

// ClaudeModel is a Claude model an admin can choose, with its price in US dollars for a million tokens.
type ClaudeModel struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Input  float64 `json:"input"`
	Output float64 `json:"output"`
	// longInput and longOutput are the prices of a prompt over longPrompt tokens, for a model that has them.
	longInput, longOutput float64
	// fallback has Claude itself hand a question that the model's safety check stops to another Claude model.
	fallback bool
}

// ClaudeModels are the choices, cheapest first. Prices: https://platform.claude.com/docs/en/about-claude/pricing
var ClaudeModels = []ClaudeModel{
	{ID: "claude-haiku-5-5", Name: "Claude Haiku 5.5", Input: 0.10, Output: 0.50, longInput: 0.50, longOutput: 2.50},
	{ID: "claude-sonnet-5-6", Name: "Claude Sonnet 5.6", Input: 2, Output: 10, fallback: true},
	{ID: "claude-opus-5-6", Name: "Claude Opus 5.6", Input: 4, Output: 20, fallback: true},
}

const longPrompt = 100_000

// dearest prices a model that is not in the list, which a fallback may pick.
var dearest = ClaudeModel{Input: 5, Output: 25}

func claudeModel(id string) ClaudeModel {
	if i := slices.IndexFunc(ClaudeModels, func(m ClaudeModel) bool { return m.ID == id }); i >= 0 {
		return ClaudeModels[i]
	}

	return dearest
}

// micros is the price of one answer in millionths of a US dollar, which is what one token costs at a dollar a million.
func (m ClaudeModel) micros(input, output int64) int64 {
	in, out := m.Input, m.Output
	if input > longPrompt && m.longInput > 0 {
		in, out = m.longInput, m.longOutput
	}

	return int64(math.Ceil(float64(input)*in + float64(output)*out))
}

const (
	// claudeRoom is the longest answer with its thinking. Claude counts both, so a room as small as Groq's cuts it short.
	claudeRoom = 16_000
	// claudeLeast is the shortest time an answer gets, because Claude thinks before it writes.
	claudeLeast = 90 * time.Second
	// claudeBusy is longer than shortWait, so another service is asked at once instead of waiting for Claude.
	claudeBusy = 5 * time.Second
)

// throughApp sends the SDK's requests with the app's own HTTP client, which tests can fake.
type throughApp struct{ idle time.Duration }

func (t throughApp) Do(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	send := httpclient.Timeout(t.idle).Body(body, "application/json")
	for name := range req.Header {
		send = send.Header(name, strings.Join(req.Header.Values(name), ","))
	}

	return send.Stream(req.Context(), req.Method, req.URL.String())
}

func (c *Client) claude(ctx context.Context, req Request) (string, usage, error) {
	timeout := max(req.Timeout, claudeLeast)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		option.WithAPIKey(c.ClaudeKey),
		option.WithHTTPClient(throughApp{timeout}),
		// The callers retry, and ask another service first.
		option.WithMaxRetries(0),
	)

	stream := client.Beta.Messages.NewStreaming(ctx, claudeParams(c.ClaudeModel, req))
	defer stream.Close()
	var message anthropic.BetaMessage
	for stream.Next() {
		event := stream.Current()
		if err := message.Accumulate(event); err != nil {
			return "", claudeUsage(c.ClaudeModel, message.Usage), err
		}
		if req.OnText != nil && event.Type == "content_block_delta" && event.Delta.Type == "text_delta" {
			req.OnText(event.Delta.Text)
		}
	}
	used := claudeUsage(c.ClaudeModel, message.Usage)
	if err := stream.Err(); err != nil {
		return "", used, claudeError(err)
	}

	var text strings.Builder
	for _, block := range message.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	switch message.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return "", used, errors.New("Claude declined to answer")
	case anthropic.BetaStopReasonSchemaEnforcementFailed:
		return "", used, errors.New("the answer did not fit its form")
	case anthropic.BetaStopReasonMaxTokens:
		if req.Text && text.Len() > 0 {
			text.WriteString(CutOff)
			if req.OnText != nil {
				req.OnText(CutOff)
			}
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", used, errors.New("empty answer")
	}

	return text.String(), used, nil
}

func claudeParams(model string, req Request) anthropic.BetaMessageNewParams {
	system := req.System
	output := anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow}
	switch req.Reasoning {
	case "medium":
		output.Effort = anthropic.BetaOutputConfigEffortMedium
	case "high":
		output.Effort = anthropic.BetaOutputConfigEffortHigh
	}
	switch {
	case req.Text:
	case req.Schema != nil:
		output.Format = anthropic.BetaJSONOutputFormatParam{Schema: req.Schema}
	default:
		system += "\n\nReply with only the JSON, with no other words and no code fence."
	}

	var messages []anthropic.BetaMessageParam
	for _, turn := range req.History {
		block := anthropic.NewBetaTextBlock(turn.Content)
		switch {
		case turn.Role != "assistant":
			messages = append(messages, anthropic.NewBetaUserMessage(block))
		case len(messages) > 0:
			// The first turn must be the person's, and a long chat may have been cut before an answer.
			messages = append(messages, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{
				Content: []anthropic.BetaContentBlockParamUnion{block},
			}})
		}
	}
	var ask []anthropic.BetaContentBlockParamUnion
	for _, img := range req.Images {
		ask = append(ask, anthropic.NewBetaImageBlock(anthropic.BetaBase64ImageSourceParam{
			Data: base64.StdEncoding.EncodeToString(img.Data), MediaType: anthropic.BetaBase64ImageSourceMediaType(img.MIME),
		}))
	}

	params := anthropic.BetaMessageNewParams{
		Model:        anthropic.Model(model),
		MaxTokens:    int64(max(claudeRoom, req.MaxTokens)),
		System:       []anthropic.BetaTextBlockParam{{Text: system}},
		Messages:     append(messages, anthropic.NewBetaUserMessage(append(ask, anthropic.NewBetaTextBlock(req.Prompt))...)),
		OutputConfig: output,
	}
	if claudeModel(model).fallback {
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}

	return params
}

// claudeUsage adds up an answer. When a fallback answered, each model that worked on it is listed and priced by itself.
func claudeUsage(model string, u anthropic.BetaUsage) usage {
	if len(u.Iterations) == 0 {
		return usage{tokens: int(u.InputTokens + u.OutputTokens), micros: claudeModel(model).micros(u.InputTokens, u.OutputTokens)}
	}
	var sum usage
	for _, part := range u.Iterations {
		answered := model
		if part.Model != "" {
			answered = string(part.Model)
		}
		sum.tokens += int(part.InputTokens + part.OutputTokens)
		sum.micros += claudeModel(answered).micros(part.InputTokens, part.OutputTokens)
	}

	return sum
}

// claudeError puts the SDK's error in the words the other providers' errors use, which Problem sorts.
func claudeError(err error) error {
	var failed *anthropic.Error
	if !errors.As(err, &failed) {
		return err
	}
	switch failed.StatusCode {
	case http.StatusTooManyRequests:
		wait := MaxWait + time.Second
		if failed.Response != nil {
			if seconds, err := strconv.ParseFloat(failed.Response.Header.Get("Retry-After"), 64); err == nil {
				wait = time.Duration(seconds * float64(time.Second))
			}
		}
		return &RateLimited{Wait: max(wait, claudeBusy), Message: short(failed.Message)}
	case 529:
		return &RateLimited{Wait: claudeBusy, Message: "Claude is busy"}
	}

	return fmt.Errorf("status %d: %s", failed.StatusCode, short(failed.Message))
}
