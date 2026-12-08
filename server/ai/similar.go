package ai

import "strings"

// Similarity scores two question texts from 0 (unrelated) to 1 (same), using the higher of word and letter-trigram overlap.
func Similarity(a, b string) float64 {
	a, b = Normalize(a), Normalize(b)
	if a == "" || b == "" {
		return 0
	}

	return max(jaccard(strings.Fields(a), strings.Fields(b)), jaccard(trigrams(a), trigrams(b)))
}

// TooSimilar reports whether text is a near-duplicate of any of the others.
func TooSimilar(text string, others []string) bool {
	for _, o := range others {
		if Similarity(text, o) >= 0.6 {
			return true
		}
	}

	return false
}

func trigrams(s string) []string {
	r := []rune(strings.ReplaceAll(s, " ", ""))
	if len(r) < 3 {
		return []string{string(r)}
	}

	out := make([]string, 0, len(r)-2)
	for i := 0; i+3 <= len(r); i++ {
		out = append(out, string(r[i:i+3]))
	}

	return out
}

func jaccard(a, b []string) float64 {
	setA, setB := map[string]bool{}, map[string]bool{}
	for _, x := range a {
		setA[x] = true
	}
	for _, x := range b {
		setB[x] = true
	}

	shared := 0
	for x := range setA {
		if setB[x] {
			shared++
		}
	}

	union := len(setA) + len(setB) - shared
	if union == 0 {
		return 0
	}

	return float64(shared) / float64(union)
}
