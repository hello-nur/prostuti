package ai

import (
	"errors"
	"regexp"
	"strings"
)

// What went wrong with a provider, as far as a student can do something about it.
const (
	ProblemLimit = "limit"
	ProblemKey   = "key"
	// ProblemCredit is a paid service whose account has no money left.
	ProblemCredit = "credit"
	ProblemOther  = "other"
)

// Problem sorts the text of a provider's error.
func Problem(message string) string {
	msg := strings.ToLower(message)
	switch {
	case strings.Contains(msg, "credit balance"):
		return ProblemCredit
	case strings.Contains(msg, "status 429"), strings.Contains(msg, "rate limited"):
		return ProblemLimit
	case strings.Contains(msg, "status 401"), strings.Contains(msg, "status 403"),
		strings.Contains(msg, "invalid api key"), strings.Contains(msg, "api key not valid"), strings.Contains(msg, "api_key_invalid"):
		return ProblemKey
	default:
		return ProblemOther
	}
}

var perDay = regexp.MustCompile(`(?i)per day|\((TPD|RPD)\)`)

// DayLimited reports whether a provider refused because a limit counted by the day is used up, not one by the minute.
func DayLimited(err error) bool {
	return Problem(err.Error()) == ProblemLimit && perDay.MatchString(err.Error())
}

// Reason turns a provider's error into words a student can act on.
func Reason(err error) string {
	var limited *RateLimited
	problem := Problem(err.Error())
	if errors.As(err, &limited) {
		problem = ProblemLimit
	}
	switch problem {
	case ProblemLimit:
		return "the limit is used up for now. Try again in a minute"
	case ProblemCredit:
		return "the account has no credit left. Add credit on the service's website"
	case ProblemKey:
		return "the key is not valid. Copy it again from the website and save it"
	default:
		return "could not reach the service. Try again in a minute"
	}
}
