package links

import (
	"strings"
	"testing"

	"go.laravel.com/web"
)

func TestOnlyTheRightKindAndKeyOpenALink(t *testing.T) {
	s := New("one")
	seen := map[string]bool{}
	for _, id := range []int64{1, 2, 3, 1000, maxID} {
		text := s.Seal("StudyGroup", id)
		if len(text) != size || strings.Trim(text, letters) != "" || seen[text] {
			t.Fatalf("Seal(%d) = %q", id, text)
		}
		seen[text] = true
		if got, ok := s.Open("StudyGroup", text); !ok || got != id {
			t.Fatalf("Open(%q) = %d, %v; want %d", text, got, ok, id)
		}
		if _, ok := s.Open("Exam", text); ok {
			t.Fatal("the letters of a group opened an exam")
		}
		if _, ok := New("two").Open("StudyGroup", text); ok {
			t.Fatal("another key opened the letters")
		}
		if got, ok := New("two", "one").Open("StudyGroup", text); !ok || got != id {
			t.Fatal("the key the site had before does not open its links")
		}
		if got, ok := s.OpenAny(text); !ok || got != id {
			t.Fatalf("OpenAny(%q) = %d, %v", text, got, ok)
		}
		for i := range text {
			changed := text[:i] + string(letters[(strings.IndexByte(letters, text[i])+1)%len(letters)]) + text[i+1:]
			if _, ok := s.OpenAny(changed); ok {
				t.Fatalf("%q opened with one letter changed", changed)
			}
		}
	}
	for _, text := range []string{"", "1", "12345678901234567", strings.Repeat("z", size), "আ" + strings.Repeat("a", 14)} {
		if _, ok := s.OpenAny(text); ok {
			t.Errorf("%q opened", text)
		}
	}
	if got := s.Seal("StudyGroup", 0); got != "" {
		t.Errorf("no record is %q, want nothing", got)
	}
}

func TestAPagesNumbersOfRecordsAreSealed(t *testing.T) {
	s := New("one")
	Use([]web.Route{
		{Methods: []string{"GET"}, URI: "/groups/{group}"},
		{Methods: []string{"GET"}, URI: "/circulars/{circular}"},
	})
	defer Use(nil)
	group, user, chapter := s.Seal("StudyGroup", 7), s.Seal("User", 3), s.Seal("Chapter", 9)

	body := `{"component":"Friends","props":{"group":{"id":7,"owner_id":3,"goal":7,"name":"a \"b\" 7"},"groups":{"data":[{"id":7}],"next_page_url":"/groups/7?page=2&user_id=3"},` +
		`"owner_id":null,"link":"/groups/7","url":"/circulars/7","chapter_ids":[9,0]},"url":"/friends"}`
	want := `{"component":"Friends","props":{"group":{"id":"` + group + `","owner_id":"` + user + `","goal":7,"name":"a \"b\" 7"},"groups":{"data":[{"id":"` + group +
		`"}],"next_page_url":"/groups/` + group + `?page=2&user_id=` + user + `"},"owner_id":null,"link":"/groups/` + group + `","url":"/circulars/7","chapter_ids":["` + chapter + `",""]},"url":"/friends"}`
	got, err := s.JSON("Friends", []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	got, err = s.JSON("Subjects/Show", []byte(`{"props":{"mastery":{"9":{"level":3}}}}`))
	if want := `{"props":{"mastery":{"` + chapter + `":{"level":3}}}}`; err != nil || string(got) != want {
		t.Errorf("got %s, %v; want %s", got, err, want)
	}

	if _, err := s.JSON("Friends", []byte(`{"props":{"wombat_id":4,"scores":{"4":1}}}`)); err == nil || !strings.Contains(err.Error(), "wombat_id") ||
		!strings.Contains(err.Error(), "scores{}") {
		t.Errorf("unknown numbers of records gave %v", err)
	}
}
