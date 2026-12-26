package ai

import "testing"

func TestOnlyDraftsInTheLanguageAskedForAreUsed(t *testing.T) {
	draft := func(q string, options ...string) Draft {
		return Draft{Question: q, Options: options, AnswerText: options[0]}
	}
	bangla, english := Brief{Language: "bn"}, Brief{Language: "en"}
	for name, c := range map[string]struct {
		brief Brief
		draft Draft
		want  int
	}{
		"bangla":                  {bangla, draft("ত্বরণের একক কোনটি?", "m/s²", "m/s", "N m", "kg m/s"), 1},
		"bangla scientific names": {bangla, draft("মানুষের বৈজ্ঞানিক নাম কী?", "Homo sapiens", "Oryza sativa", "Panthera tigris", "Mangifera indica"), 1},
		"english options":         {bangla, draft("কোনটি ভুল?", "Range depends on initial speed", "ভর", "বেগ", "সময়"), 0},
		"english asked in bangla": {english, draft("ত্বরণের একক কোনটি?", "m/s²", "m/s", "N", "kg"), 0},
		"made-up board":           {bangla, draft("ত্বরণের একক কোনটি? [ঢাকা বোর্ড ২০২৩]", "m/s²", "m/s", "N m", "kg m/s"), 0},
		"made-up board, short":    {english, draft("Which is the unit of force? (Dhaka Board '23)", "newton", "joule", "watt", "pascal"), 0},
		"a board without a year":  {english, draft("A wooden board 2 m long balances at its centre. Why?", "Equal moments", "Equal masses", "No weight", "Friction"), 1},
		"english":                 {english, draft("Which is the unit of force?", "newton", "joule", "watt", "pascal"), 1},
	} {
		if got := len(c.brief.usable([]Draft{c.draft})); got != c.want {
			t.Errorf("%s: want %d drafts, got %d", name, c.want, got)
		}
	}
}

func TestAHardSetTurnsDownPlainRecallOnly(t *testing.T) {
	for _, c := range []struct {
		difficulty, level int
		want              bool
	}{{5, 1, false}, {5, 2, true}, {4, 3, true}, {1, 2, true}, {1, 4, false}, {3, 5, false}, {0, 1, true}, {5, 0, true}} {
		if got := (Brief{Difficulty: c.difficulty}).levelFits(c.level); got != c.want {
			t.Errorf("difficulty %d, level %d: want %v", c.difficulty, c.level, c.want)
		}
	}
}
