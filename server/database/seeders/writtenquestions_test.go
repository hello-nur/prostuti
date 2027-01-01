package seeders

import (
	"slices"
	"testing"

	"app/ai"
	"app/models"
)

func TestWrittenQuestionsAreCompleteAndNeverRepeat(t *testing.T) {
	all, err := ReadWrittenQuestions()
	if err != nil {
		t.Fatal(err)
	}
	earlier := map[string][]ai.Asked{}
	for _, q := range all {
		in := q.Input
		if in.Difficulty < 2 || in.Difficulty > 4 {
			t.Errorf("%s %d: difficulty %d: %q", q.Subject, q.Chapter, in.Difficulty, in.Stem)
		}
		key := q.Subject + string(in.Type)
		question := ai.Asked{Stem: in.Stem}
		if in.Type == models.MCQ {
			question.Answer = in.Options[in.Correct]
		}
		repeats := question.Repeats
		if len(in.Sources) > 0 {
			// Real exams ask "which is not correct?" again and again, about other things.
			repeats = func(other ai.Asked) bool {
				return ai.Normalize(question.Stem) == ai.Normalize(other.Stem) && ai.Normalize(question.Answer) == ai.Normalize(other.Answer)
			}
		}
		if slices.ContainsFunc(earlier[key], repeats) {
			t.Errorf("%s %d repeats a question: %q", q.Subject, q.Chapter, in.Stem)
		}
		earlier[key] = append(earlier[key], question)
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
