package seo

import (
	"testing"

	"app/lang"
	"app/settings"
)

func TestFillPutsNamesInAndDropsEmptyBrackets(t *testing.T) {
	for _, c := range []struct {
		text   string
		values Blanks
		want   string
	}{
		{"{chapter} ({chapter_en}) MCQ", Blanks{"chapter": "গতি", "chapter_en": "Motion"}, "গতি (Motion) MCQ"},
		{"{chapter} ({chapter_en}) MCQ", Blanks{"chapter": "Motion", "chapter_en": "Motion"}, "Motion MCQ"},
		{"{circular} ({organisation}): dates", Blanks{"circular": "BUET"}, "BUET: dates"},
		{"One.\n\nTwo {x}  three.", nil, "One.\n\nTwo three."},
	} {
		if got := Fill(c.text, c.values); got != c.want {
			t.Errorf("Fill(%q) = %q, want %q", c.text, got, c.want)
		}
	}
	if got := Fill("{class}", Blanks{"class": "{site}"}); got != "{site}" {
		t.Errorf("a value was filled in again: %q", got)
	}
}

func TestCountUsesTheCommasOfBangladesh(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1620: "1,620", 143382: "1,43,382", 12345678: "1,23,45,678"} {
		if got := Count(n); got != want {
			t.Errorf("Count(%d) = %s, want %s", n, got, want)
		}
	}
}

func TestEveryPageComesWithWordsInBothLanguages(t *testing.T) {
	if len(BuiltIn) != len(Kinds) {
		t.Errorf("pages.json has %d pages, Kinds has %d", len(BuiltIn), len(Kinds))
	}
	for _, kind := range Kinds {
		page := BuiltIn[kind.Key]
		if (page.IntroBn != "") != kind.Intro || (page.IntroEn != "") != kind.Intro {
			t.Errorf("%s: opening words and Kind.Intro do not agree", kind.Key)
		}
		for _, text := range []string{page.TitleBn, page.TitleEn, page.DescriptionBn, page.DescriptionEn} {
			if text == "" {
				t.Errorf("%s: a title or description is missing", kind.Key)
			}
		}
		for _, text := range []string{page.TitleBn, page.TitleEn, page.DescriptionBn, page.DescriptionEn, page.IntroBn, page.IntroEn} {
			if unknown := kind.Unknown(text); len(unknown) > 0 {
				t.Errorf("%s: cannot fill %v", kind.Key, unknown)
			}
		}
	}
	home := WordsOf(BuiltIn["home"], lang.Bangla, Blanks{"questions": "10"}, settings.DefaultWebsite())
	if len(home.Intro.Paragraphs()) != 3 {
		t.Errorf("home: %d paragraphs", len(home.Intro.Paragraphs()))
	}
}
