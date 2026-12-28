package ai

import (
	"errors"
	"testing"
)

func TestOnlyThePageOfAWholeBoardPaperProvesItsBoardAndYear(t *testing.T) {
	b := PaperBrief{Exam: "SSC", Board: "Dhaka", Year: 2024}
	for title, want := range map[string]bool{
		"এসএসসি ২০২৪ বাংলা ২য় পত্র প্রশ্ন ও সমাধান (ঢাকা বোর্ড) - ব্যাকরণ স্কুল": true,
		"SSC 2024 ঢাকা বোর্ড বাংলা ২য় পত্র প্রশ্ন":                               true,
		"SSC Bangla 2nd Paper Dhaka Board MCQ Question & Answer 2024":             true,
		"১ম পরিচ্ছেদ: ভাষা ও বাংলা ভাষা | SSC বোর্ড প্রশ্ন":                       false,
		"এসএসসি ২০২৪ বাংলা ২য় পত্র বহুনির্বাচনি সকল বোর্ড":                       false,
		"SSC 2024 Dhaka Board and Rajshahi Board Bangla MCQ":                      false,
		"SSC Dhaka Board Bangla 2nd Paper 2023":          false,
		"SSC Dhaka Board Bangla 2nd Paper 2023 and 2024": false,
		"HSC 2024 Dhaka Board Bangla 2nd Paper":          false,
	} {
		if got := b.shows(title); got != want {
			t.Errorf("%s: want %v, got %v", title, want, got)
		}
	}
	if !(PaperBrief{Exam: "HSC", Board: "Mymensingh", Year: 2025}).shows("এইচএসসি ২০২৫ ময়মনসিংহ বোর্ড") {
		t.Error("want both spellings of য় read alike")
	}

	found := []page{{"SSC 2024 Dhaka Board Bangla", "https://a.test/paper/"}}
	if _, ok := b.proof("https://a.test/paper", found, []string{"https://a.test/paper/"}); !ok {
		t.Error("want an opened page accepted")
	}
	bangla := []page{{"SSC 2024 ঢাকা বোর্ড পদার্থ বিজ্ঞান প্রশ্ন", "https://a.test/%E0%A6%AA%E0%A6%A6"}, {"SSC 2024 Sylhet Board", "https://a.test/other"}}
	if _, ok := b.proof("https://a.test/পদ", bangla, []string{bangla[0].url}); !ok {
		t.Error("want a Bangla address accepted without its percent signs")
	}
	if _, ok := b.proof("https://a.test/garbled", bangla, []string{bangla[0].url}); !ok {
		t.Error("want the only opened page taken for a garbled address")
	}
	if _, ok := b.proof("https://a.test/garbled", bangla, []string{bangla[0].url, bangla[1].url}); ok {
		t.Error("want a garbled address refused when several pages were opened")
	}
	if _, ok := b.proof("", bangla, []string{bangla[0].url}); ok {
		t.Error("want no page when the AI says it found none")
	}
	if _, ok := b.proof("https://a.test/paper", found, nil); ok {
		t.Error("want a page that was only listed refused")
	}
}

func TestAGlanceAtTheRightPageIsNotTheSameAsNoPage(t *testing.T) {
	b := PaperBrief{Exam: "SSC", Board: "Dhaka", Year: 2024}
	found := []page{{"SSC 2024 Dhaka Board Physics", "https://a.test/right"}, {"SSC Physics suggestion", "https://a.test/wrong"}}
	if err := b.noPaper(found, []string{"https://a.test/right"}); !errors.Is(err, errGlance) || !errors.Is(err, ErrNoPaper) {
		t.Errorf("want a second look at the right page, got %v", err)
	}
	if err := b.noPaper(found, []string{"https://a.test/wrong"}); errors.Is(err, errGlance) || !errors.Is(err, ErrNoPaper) {
		t.Errorf("want no second look at a wrong page, got %v", err)
	}
}
