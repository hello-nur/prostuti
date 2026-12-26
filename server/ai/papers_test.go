package ai

import "testing"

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
	if _, ok := b.proof("https://a.test/paper", found, nil); ok {
		t.Error("want a page that was only listed refused")
	}
}
