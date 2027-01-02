package ai

import (
	"regexp"
	"slices"
	"strings"
)

// Asked is what tells one question from another: its text and, for one with options, the right option.
type Asked struct{ Stem, Answer string }

// alikeAt is how alike two texts must be, from 0 to 1, to ask the same thing.
const alikeAt = 0.6

var (
	formula  = regexp.MustCompile(`\$[^$]+\$`)
	quantity = regexp.MustCompile(`[0-9০-৯]+(\.[0-9০-৯]+)?`)
)

// Repeats reports whether two questions of a subject ask the same thing. Multiple-choice questions may be worded alike
// when both have a short answer and the answers differ, as with the symbols of sodium and of helium. Longer answers may
// say the same thing in other words, so there the wording decides.
func (q Asked) Repeats(other Asked) bool {
	return !q.differs(other) && alike(q.Stem, other.Stem)
}

func (q Asked) differs(other Asked) bool {
	const short = 5

	return Normalize(q.Stem) != Normalize(other.Stem) &&
		q.Answer != "" && other.Answer != "" && Normalize(q.Answer) != Normalize(other.Answer) &&
		len(strings.Fields(q.Answer)) <= short && len(strings.Fields(other.Answer)) <= short
}

// alike reports whether two texts ask the same thing. "What is the value of …" is most of many maths questions, so ones
// worded alike still differ when their formulas do, or when they have none and their numbers differ.
func alike(a, b string) bool {
	return Similarity(a, b) >= alikeAt && sameValues(a, b)
}

func sameValues(a, b string) bool {
	inA, inB := formula.FindAllString(a, -1), formula.FindAllString(b, -1)
	if len(inA)+len(inB) > 0 {
		return strings.Join(inA, "") == strings.Join(inB, "")
	}

	return slices.Equal(quantity.FindAllString(a, -1), quantity.FindAllString(b, -1))
}

// Bank holds the questions of a subject so that a repeat is found among many thousands without reading them all.
type Bank struct {
	questions    []Asked
	words, grams overlap
}

func NewBank(questions []Asked) *Bank {
	b := &Bank{words: newOverlap(), grams: newOverlap()}
	for _, q := range questions {
		b.Add(q)
	}

	return b
}

func (b *Bank) Add(q Asked) {
	b.questions = append(b.questions, q)
	text := Normalize(q.Stem)
	b.words.add(strings.Fields(text))
	b.grams.add(trigrams(text))
}

// Has reports whether q repeats a question of the bank.
func (b *Bank) Has(q Asked) bool {
	text := Normalize(q.Stem)
	near := append(b.words.near(strings.Fields(text)), b.grams.near(trigrams(text))...)

	return slices.ContainsFunc(near, func(i int) bool { return q.Repeats(b.questions[i]) })
}

// Twin is the place in the bank of the question most like q with the same right answer, or -1 when there is none.
func (b *Bank) Twin(q Asked) int {
	text := Normalize(q.Stem)
	twin, best := -1, 0.0
	for _, i := range append(b.words.near(strings.Fields(text)), b.grams.near(trigrams(text))...) {
		other := b.questions[i]
		if Normalize(q.Answer) != Normalize(other.Answer) || !q.Repeats(other) {
			continue
		}
		if score := Similarity(q.Stem, other.Stem); score > best || (score == best && i < twin) {
			twin, best = i, score
		}
	}

	return twin
}

// overlap finds the sets that share enough of their members with another, by which sets each member is in.
type overlap struct {
	sets  map[string][]int
	sizes *[]int
}

func newOverlap() overlap { return overlap{map[string][]int{}, &[]int{}} }

func (o overlap) add(members []string) {
	members = distinct(members)
	for _, m := range members {
		o.sets[m] = append(o.sets[m], len(*o.sizes))
	}
	*o.sizes = append(*o.sizes, len(members))
}

func (o overlap) near(members []string) []int {
	members = distinct(members)
	shared := map[int]int{}
	for _, m := range members {
		for _, i := range o.sets[m] {
			shared[i]++
		}
	}
	var near []int
	for i, n := range shared {
		if float64(n) >= alikeAt*float64(len(members)+(*o.sizes)[i]-n) {
			near = append(near, i)
		}
	}

	return near
}

func distinct(members []string) []string {
	members = slices.Clone(members)
	slices.Sort(members)

	return slices.Compact(members)
}
