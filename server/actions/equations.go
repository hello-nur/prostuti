package actions

import (
	"strconv"
	"strings"
	"unicode"
)

// Balanced reports whether a chemical equation such as "2H2 + O2 -> 2H2O" has as many atoms of each element on both sides.
func Balanced(equation string) bool {
	left, right, ok := strings.Cut(strings.NewReplacer("→", "->", "↑", "", "↓", "").Replace(equation), "->")
	if !ok {
		return false
	}
	a, okLeft := atoms(left)
	b, okRight := atoms(right)
	if !okLeft || !okRight || len(a) == 0 || len(a) != len(b) {
		return false
	}
	for element, n := range a {
		if b[element] != n {
			return false
		}
	}

	return true
}

func atoms(side string) (map[string]int, bool) {
	total := map[string]int{}
	for part := range strings.SplitSeq(side, "+") {
		part = strings.TrimSpace(part)
		times, rest := leadingNumber([]rune(part))
		counts, after, ok := formulaAtoms(rest, 0)
		if !ok || len(after) > 0 || len(counts) == 0 {
			return nil, false
		}
		for element, n := range counts {
			total[element] += n * times
		}
	}

	return total, true
}

// formulaAtoms reads a formula up to its end or to closing, which opens with a bracket.
func formulaAtoms(s []rune, closing rune) (map[string]int, []rune, bool) {
	counts := map[string]int{}
	for len(s) > 0 {
		inner, c := map[string]int(nil), s[0]
		switch {
		case closing != 0 && c == closing:
			return counts, s[1:], true
		case c == '(' || c == '[':
			end := map[rune]rune{'(': ')', '[': ']'}[c]
			var ok bool
			if inner, s, ok = formulaAtoms(s[1:], end); !ok {
				return nil, nil, false
			}
		case c >= 'A' && c <= 'Z':
			n := 1
			for n < len(s) && unicode.IsLower(s[n]) {
				n++
			}
			inner, s = map[string]int{string(s[:n]): 1}, s[n:]
		default:
			return nil, nil, false
		}
		times, rest := leadingNumber(s)
		for element, n := range inner {
			counts[element] += n * times
		}
		s = rest
	}

	return counts, nil, closing == 0
}

// leadingNumber takes the number off the front, which is 1 when there is none.
func leadingNumber(s []rune) (int, []rune) {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	value, err := strconv.Atoi(string(s[:n]))
	if err != nil {
		return 1, s
	}

	return value, s[n:]
}
