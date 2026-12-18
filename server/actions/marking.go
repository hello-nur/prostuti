package actions

import (
	"strings"
	"unicode"

	"app/models"
)

var bengaliDigits = strings.NewReplacer("০", "0", "১", "1", "২", "2", "৩", "3", "৪", "4", "৫", "5", "৬", "6", "৭", "7", "৮", "8", "৯", "9")

// NormalizeAnswer is how typed answers compare: case, spacing, Bangla digits and end punctuation do not matter.
func NormalizeAnswer(s string) string {
	s = bengaliDigits.Replace(strings.ToLower(s))
	s = strings.Join(strings.Fields(s), " ")

	return strings.TrimRightFunc(s, func(r rune) bool { return r == '।' || unicode.IsPunct(r) })
}

// Mark reports whether a response answers a match, order or fill question rightly, and whether it is a response of
// the right shape at all. The question needs its options, in order.
func Mark(q models.Question, r models.Response) (correct, valid bool) {
	switch q.Type {
	case models.Order:
		if len(r.Order) != len(q.Options) {
			return false, false
		}
		known := map[int64]bool{}
		for _, o := range q.Options {
			known[o.ID] = true
		}
		correct = true
		for i, id := range r.Order {
			if !known[id] {
				return false, false
			}
			delete(known, id)
			correct = correct && id == q.Options[i].ID
		}
		return correct, true
	case models.Match:
		if len(r.Pairs) != len(q.Options) {
			return false, false
		}
		correct = true
		for i, o := range q.Options {
			correct = correct && o.MatchText != nil && NormalizeAnswer(r.Pairs[i]) == NormalizeAnswer(*o.MatchText)
		}
		return correct, true
	case models.Fill:
		typed := NormalizeAnswer(r.Text)
		if typed == "" || len(r.Text) > 500 {
			return false, false
		}
		for _, o := range q.Options {
			if NormalizeAnswer(o.Text) == typed {
				return true, true
			}
		}
		return false, true
	}

	return false, false
}

// BanglaDigits writes the digits of s in Bangla.
func BanglaDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '০' + (r - '0')
		}
		return r
	}, s)
}
