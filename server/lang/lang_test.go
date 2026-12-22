package lang

import (
	"strings"
	"testing"
)

func TestInPicksOneLanguage(t *testing.T) {
	for _, c := range []struct{ message, en, bn string }{
		{"Profile saved. · প্রোফাইল সংরক্ষিত হয়েছে।", "Profile saved.", "প্রোফাইল সংরক্ষিত হয়েছে।"},
		{"Saved.", "Saved.", "সংরক্ষণ হয়েছে।"},
		{"AI practice and the tutor are turned off right now", "AI practice and the tutor are turned off right now", "AI অনুশীলন ও AI শিক্ষক এখন বন্ধ আছে।"},
		{"Physics · Motion", "Physics · Motion", "Physics · Motion"},
		{"", "", ""},
	} {
		if got := In(English, c.message); got != c.en {
			t.Errorf("English of %q: got %q", c.message, got)
		}
		if got := In(Bangla, c.message); got != c.bn {
			t.Errorf("Bangla of %q: got %q", c.message, got)
		}
	}
}

func TestEveryMessageHasItsBlanksInBangla(t *testing.T) {
	for _, m := range withBlanks {
		for _, blank := range []string{"{0}", "{1}", "{2}"} {
			if strings.Contains(m[1], blank) && !strings.Contains(m[0], blank) {
				t.Errorf("%q uses %s, which %q does not have", m[1], blank, m[0])
			}
		}
	}
	for en, bn := range messages {
		if !isBangla(bn) {
			t.Errorf("%q has no Bangla", en)
		}
	}
}
