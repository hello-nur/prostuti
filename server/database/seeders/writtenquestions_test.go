package seeders

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"app/ai"
	"app/models"
)

func TestWrittenQuestionsAreCompleteAndNeverRepeat(t *testing.T) {
	all, err := ReadWrittenQuestions()
	if err != nil {
		t.Fatal(err)
	}
	stems := map[string][]string{}
	for _, q := range all {
		in := q.Input
		if in.Difficulty < 2 || in.Difficulty > 4 {
			t.Errorf("%s %d: difficulty %d: %q", q.Subject, q.Chapter, in.Difficulty, in.Stem)
		}
		key := q.Subject + string(in.Type)
		if slices.ContainsFunc(stems[key], func(other string) bool { return repeats(in.Stem, other) }) {
			t.Errorf("%s %d repeats a question: %q", q.Subject, q.Chapter, in.Stem)
		}
		stems[key] = append(stems[key], in.Stem)
		if in.Type == models.MCQ {
			seen := map[string]bool{}
			for _, o := range in.Options {
				if seen[ai.Normalize(o)] {
					t.Errorf("%q has the option %q twice", in.Stem, o)
				}
				seen[ai.Normalize(o)] = true
			}
		}
	}
	t.Logf("%d questions", len(all))
}

var (
	formula  = regexp.MustCompile(`\$[^$]+\$`)
	quantity = regexp.MustCompile(`[0-9]+(\.[0-9]+)?`)
)

// repeats reports whether two questions ask the same thing. "What is the value of …" is most of many maths questions, so
// ones worded alike still differ when their formulas do, or when they have none and their numbers differ.
func repeats(a, b string) bool {
	if !ai.TooSimilar(a, []string{b}) {
		return false
	}
	inA, inB := formula.FindAllString(a, -1), formula.FindAllString(b, -1)
	if len(inA)+len(inB) > 0 {
		return strings.Join(inA, "") == strings.Join(inB, "")
	}

	return slices.Equal(quantity.FindAllString(a, -1), quantity.FindAllString(b, -1))
}

func TestARepeatedQuestionIsFoundButANewFormulaIsNot(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{`$\tan30^\circ$ এর মান কত?`, `$\tan60^\circ$ এর মান কত?`, false},
		{`$\tan30^\circ$ এর মান কত?`, `$\tan30^\circ$ এর মান কোনটি?`, true},
		{"কোষের শক্তিঘর কোনটি?", "কোষের শক্তিঘর কোনটিকে বলে?", true},
		{"5 cm ব্যাসার্ধের বৃত্তের ব্যাস কত?", "7 cm ব্যাসার্ধের বৃত্তের ব্যাস কত?", false},
	} {
		if got := repeats(c.a, c.b); got != c.want {
			t.Errorf("repeats(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestMathsQuestionsHaveThreePartsAndAnswersOnManyLines(t *testing.T) {
	q, err := readWritten("# cq 3\nx + y = 5\n? ক?\n> 5\n? খ?\n> প্রথম ধাপ\nবা, x = 2\n? গ?\n> 3")
	if err != nil {
		t.Fatal(err)
	}
	if q.Stem != "x + y = 5" || q.Parts[1].ModelAnswer != "প্রথম ধাপ\nবা, x = 2" {
		t.Errorf("read %+v", q)
	}
	for i, want := range []int{2, 4, 4} {
		if q.Parts[i].Marks != want {
			t.Errorf("part %d has %d marks, want %d", i+1, q.Parts[i].Marks, want)
		}
	}
}
