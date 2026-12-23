package ai

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/httpclient"
)

func TestTheWaitForALimitIsReadFromTheMessage(t *testing.T) {
	for message, want := range map[string]time.Duration{
		"Please try again in 180ms. Need more tokens?":  180 * time.Millisecond,
		"Please try again in 10.86s.":                   10860 * time.Millisecond,
		"Please try again in 7m20.208s.":                7*time.Minute + 20208*time.Millisecond,
		"Please try again in 1h2m3s.":                   time.Hour + 2*time.Minute + 3*time.Second,
		"Too many requests, with no time to wait given": MaxWait + time.Second,
	} {
		var limited *RateLimited
		if err := rateLimit(&httpclient.Response{Status: 429, Body: []byte(message)}); !errors.As(err, &limited) || limited.Wait != want {
			t.Errorf("%q: want %s, got %v", message, want, err)
		}
	}

	var limited *RateLimited
	if err := rateLimit(&httpclient.Response{Status: 429, Body: []byte("Request too large for model")}); errors.As(err, &limited) {
		t.Error("a request over the limit by itself must not be waited for")
	}
}
