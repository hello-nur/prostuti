package seeders

import (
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
		if in.Difficulty < 2 || in.Difficulty > 4 || in.Translation == nil {
			t.Errorf("%s %d: difficulty %d or no English: %q", q.Subject, q.Chapter, in.Difficulty, in.Stem)
		}
		key := q.Subject + string(in.Type)
		if ai.TooSimilar(in.Stem, stems[key]) {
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
