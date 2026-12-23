package ai

import "testing"

func TestAMultiStatementQuestionPutsEachStatementOnItsLine(t *testing.T) {
	q := QuestionText{
		Stem:    "বৈজ্ঞানিক নামের নিয়ম: i) গণের প্রথম অক্ষর বড়, ii) প্রজাতির প্রথম অক্ষর বড়, iii) নাম ইটালিক। নিচের কোনটি সঠিক?",
		Options: []string{"i ও ii", "i ও iii", "ii ও iii", "i, ii ও iii"}, Explanation: "প্রজাতির নাম ছোট অক্ষরে শুরু হয়।",
	}
	want := "বৈজ্ঞানিক নামের নিয়ম:\ni. গণের প্রথম অক্ষর বড়\nii. প্রজাতির প্রথম অক্ষর বড়\niii. নাম ইটালিক।\nনিচের কোনটি সঠিক?"
	if !goodMCQ(&q) || q.Stem != want {
		t.Fatalf("got %q", q.Stem)
	}
	q.Explanation = "পাঠ্যে বলা হয়েছে প্রজাতির নাম ছোট অক্ষরে শুরু হয়।"
	if goodMCQ(&q) {
		t.Error("an explanation must not point at a text the student does not see")
	}
}

func TestAQuestionNeedsProofFromTheChapter(t *testing.T) {
	b := PoolBrief{Facts: "- **রাইবোজোম** প্রোটিন তৈরি করে। এটি আদিকোষেও থাকে।"}
	if !b.supports("রাইবোজোম প্রোটিন তৈরি করে।") {
		t.Error("want a copied sentence accepted without its formatting")
	}
	if b.supports("মাইটোকন্ড্রিয়ায় শ্বসনের ক্রেবস চক্র ঘটে।") {
		t.Error("want a sentence that is not in the text refused")
	}
}
