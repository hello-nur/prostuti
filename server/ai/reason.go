package ai

import (
	"errors"
	"strings"
)

// Reason turns a provider's error into words a student can act on.
func Reason(err error) string {
	msg := strings.ToLower(err.Error())
	var limited *RateLimited
	switch {
	case errors.As(err, &limited), strings.Contains(msg, "status 429"), strings.Contains(msg, "rate limited"):
		return "the free limit is used up for now. Try again in a minute"
	case strings.Contains(msg, "status 401"), strings.Contains(msg, "status 403"),
		strings.Contains(msg, "invalid api key"), strings.Contains(msg, "api key not valid"), strings.Contains(msg, "api_key_invalid"):
		return "the key is not valid. Copy it again from the website and save it"
	default:
		return "could not reach the service. Try again in a minute"
	}
}
