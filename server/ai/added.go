package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"

	"go.laravel.com/httpclient"
)

// Added is a service an admin added, which speaks OpenAI's chat completions format.
type Added struct {
	Provider string
	Address  string
	Key      string
	// NoKey says that the service also answers without a key.
	NoKey bool
	Model string
	// MoreModels are asked in this order when Model fails.
	MoreModels []string
	Photos     bool
	// Input and Output are the prices in US dollars for a million tokens; both are 0 for a free service.
	Input, Output float64
	// MonthlyDollars is the most the site's key may spend in a calendar month, for a service with prices.
	MonthlyDollars float64
	// backup says that another model is asked when this one fails, so a slow one is not given extra time.
	backup bool
}

// ready reports whether the service can be asked.
func (a Added) ready() bool { return a.Key != "" || a.NoKey }

func (a Added) paid() bool { return a.Input > 0 || a.Output > 0 }

func (a Added) openAI() bool { return strings.HasPrefix(a.Address, "https://api.openai.com/") }

// addedRoom is the longest answer with its thinking, which these services count together.
const addedRoom = 8_000

// addedLeast is the shortest time an answer gets, because many of these models think before they write.
const addedLeast = 90 * time.Second

// outside connects to public addresses only, so a service's name cannot lead into the server's own network.
var outside = func() http.RoundTripper {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		to, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if ip := to.Addr().Unmap(); !ip.IsGlobalUnicast() || ip.IsPrivate() {
			return errors.New("the address of this AI service is not a public website")
		}
		return nil
	}}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = dialer.DialContext

	return transport
}()

func (a Added) client(timeout time.Duration) *httpclient.Client {
	client := httpclient.Timeout(timeout).Transport(outside).
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })
	if a.Key == "" {
		return client
	}

	return client.Token(a.Key)
}

func (a Added) ask(ctx context.Context, req Request) (string, usage, error) {
	if !a.backup {
		req.Timeout = max(req.Timeout, addedLeast)
	}
	ctx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()
	system := req.System
	if !req.Text {
		system += "\n\nReply with only the JSON, with no other words and no code fence."
	}
	plain := map[string]any{"model": a.Model, "messages": chatMessages(system, req)}
	full := map[string]any{"model": a.Model, "messages": plain["messages"]}
	room := max(addedRoom, req.MaxTokens)
	if a.openAI() {
		// OpenAI's newer models refuse max_tokens, and count their thinking as part of the answer.
		full["max_completion_tokens"], full["reasoning_effort"] = 2*room, "low"
		if req.Reasoning == "medium" || req.Reasoning == "high" {
			full["reasoning_effort"] = req.Reasoning
		}
	} else {
		full["max_tokens"] = room
	}
	if !req.Text {
		full["response_format"] = map[string]string{"type": "json_object"}
	} else if req.OnText != nil {
		full["stream_options"] = map[string]bool{"include_usage": true}
	}

	text, used, err := a.send(ctx, full, req)
	// Companies differ in the options they know. One that refuses them gets only the question.
	var refused *refusedOptions
	if errors.As(err, &refused) {
		text, used, err = a.send(ctx, plain, req)
	}

	return text, used, err
}

// refusedOptions is a reply that says the request itself is wrong. Nothing was written, so nothing was paid.
type refusedOptions struct{ error }

func (a Added) send(ctx context.Context, body map[string]any, req Request) (string, usage, error) {
	url := strings.TrimRight(a.Address, "/") + "/chat/completions"
	if req.Text && req.OnText != nil {
		text, tokens, err := chatStream(ctx, a.client(req.Timeout), url, body, req, a.failure)
		return text, a.usage(req, text, tokens), err
	}

	res, err := a.client(req.Timeout).JSON(body).Post(ctx, url)
	if err != nil {
		return "", usage{}, err
	}
	if res.Status >= 300 {
		return "", usage{}, a.failure(res)
	}
	type reply struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage chatTokens `json:"usage"`
	}
	out, err := res.JSON[reply]()
	if err != nil {
		return "", usage{}, err
	}
	text := ""
	if len(out.Choices) > 0 {
		text = out.Choices[0].Message.Content
	}
	used := a.usage(req, text, out.Usage)
	if strings.TrimSpace(text) == "" {
		return "", used, errors.New("empty answer")
	}
	if req.Text && out.Choices[0].FinishReason == "length" {
		text += CutOff
	}

	return text, used, nil
}

// chatTokens is what an answer in OpenAI's format says it used.
type chatTokens struct {
	Input  int `json:"prompt_tokens"`
	Output int `json:"completion_tokens"`
	Total  int `json:"total_tokens"`
}

// usage prices an answer. When a paid service does not say what it used, two letters count as a token, which is more than
// it really is, so the monthly limit still holds.
func (a Added) usage(req Request, text string, t chatTokens) usage {
	if t.Input+t.Output == 0 && a.paid() && text != "" {
		letters := len([]rune(req.System)) + len([]rune(req.Prompt))
		for _, turn := range req.History {
			letters += len([]rune(turn.Content))
		}
		t.Input, t.Output = letters/2, len([]rune(text))/2
	}

	return usage{
		tokens: max(t.Total, t.Input+t.Output),
		micros: int64(math.Ceil(float64(t.Input)*a.Input + float64(t.Output)*a.Output)),
	}
}

func (a Added) failure(res *httpclient.Response) error {
	var body struct {
		Error struct {
			Code any `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(res.Body, &body)
	switch {
	case res.Status == http.StatusPaymentRequired, body.Error.Code == "insufficient_quota":
		return fmt.Errorf("the credit balance is used up: %w", failure(res))
	case res.Status == http.StatusTooManyRequests:
		return rateLimit(res)
	case res.Status == http.StatusBadRequest, res.Status == http.StatusUnprocessableEntity:
		return &refusedOptions{failure(res)}
	}

	return failure(res)
}

// chatMessages is a request as the messages of OpenAI's format.
func chatMessages(system string, req Request) []map[string]any {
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
	messages := []map[string]any{{"role": "system", "content": system}}
	for _, turn := range req.History {
		messages = append(messages, map[string]any{"role": turn.Role, "content": turn.Content})
	}

	return append(messages, map[string]any{"role": "user", "content": user})
}
