package ai

import (
	"strings"
	"testing"
)

func TestTheTutorRemembersTheNewestMessagesWhole(t *testing.T) {
	list := strings.Repeat("১. গতি কাকে বলে?\n", 25)
	history := []Turn{{"user", "Give me 25 questions"}, {"assistant", list}, {"user", "Now answer them"}}
	if got := remember(history, tutorMemory); len(got) != 3 || got[1].Content != list {
		t.Fatalf("want the 25 questions kept whole, got %+v", got)
	}

	long := strings.Repeat("Photosynthesis makes food from light. ", 200)
	history = nil
	for range 30 {
		history = append(history, Turn{"user", "Tell me more"}, Turn{"assistant", long})
	}
	history = append(history, Turn{"user", "The last question"})
	got := remember(history, tutorMemory)
	total := 0
	for _, turn := range got {
		total += tokens(turn.Content)
	}
	if total > tutorMemory {
		t.Errorf("want at most %d tokens, got %d", tutorMemory, total)
	}
	if last := got[len(got)-1].Content; last != "The last question" {
		t.Errorf("want the last question kept, got %q", last)
	}
	if got[len(got)-2].Content != long {
		t.Error("want the newest answer kept whole")
	}
	if len(got) < 5 {
		t.Errorf("want a glimpse of older messages too, got %d messages", len(got))
	}
}
