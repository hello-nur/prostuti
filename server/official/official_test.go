package official

import (
	"slices"
	"testing"
)

func TestParseReadsTheListsBoardsUse(t *testing.T) {
	page := `<ul class="menu"><li><a href="/">হোম</a></li><li><a href="/about">বোর্ড পরিচিতি</a><ul><li><a href="#">x</a></li></ul></li></ul>
	<table><tr><th>নং</th><th>শিরোনাম</th></tr>
	<tr><td>১</td><td>২০২৭ সালের এসএসসি পরীক্ষার সময়সূচি</td><td><a href="/files/a.pdf">PDF</a></td><td>২২-১২-২০২৬</td><td><a href="/pages/notices/1">দেখুন</a></td></tr>
	<tr><td><a href="uploads/b.pdf">SSC 2027 form fill-up notice</a></td><td>2026-12-07 13:06:56</td></tr></table>
	<ul><li><span>December 0 22 2026</span> <a href="https://board.gov.bd/c">একাদশ শ্রেণিতে ভর্তি সংক্রান্ত বিজ্ঞপ্তি</a></li></ul>
	<div><div><b>December 0 21 2026</b></div><p><a href="/d">২০২৬ সালের বৃত্তি পরীক্ষার ফলাফল</a></p></div>`
	entries, err := Parse("https://board.gov.bd/list/", []byte(page), false)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, e := range entries {
		got = append(got, e.Date.Format("2006-01-02")+" "+e.Link)
	}
	want := []string{
		"2026-12-22 https://board.gov.bd/files/a.pdf", "2026-12-07 https://board.gov.bd/list/uploads/b.pdf", "2026-12-22 https://board.gov.bd/c",
		"2026-12-21 https://board.gov.bd/d",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

func TestKindOfKeepsWhatStudentsNeed(t *testing.T) {
	for title, want := range map[string]string{
		"২০২৭ সালের এসএসসি পরীক্ষার সময়সূচি": Routine,
		"২০২৭ সালের এসএসসি পরীক্ষার সময়সূচী": Routine,
		"HSC Exam Routine 2027": Routine,
		"২০২৬ সালের এসএসসি পরীক্ষার ট্রান্সক্রিপ্ট বিতরণের সময়সূচি":                      Notice,
		"এসএসসি পরীক্ষা ২০২৭ এর ফরম পূরণের সময় বর্ধিতকরণের বিজ্ঞপ্তি":                    Notice,
		"বাংলা প্রথম পত্রের নমুনা প্রশ্ন":                                                 Question,
		"অর্থনীতি ১ম পত্রের নম্বর প্রদান নির্দেশিকা(Rubrics) ও নমুনা উত্তর":               Question,
		"এইচএসসি সাপ্লিমেন্টারি পরীক্ষায় ব্যবহারিক পরীক্ষার প্রশ্নপত্র-২০২৬":             Question,
		"এসএসসি পরীক্ষার প্রশ্নপত্রের প্যাকেট সংক্রান্ত":                                  "",
		"প্রশ্নব্যাংক থেকে প্রশ্নপত্র ডাউনলোড":                                            "",
		"২০২৬ সালের এসএসসি পরীক্ষায় বিশেষ চাহিদা সম্পন্ন ০১ জন পরীক্ষার্থীর সময় বৃদ্ধি": "",
		"Name Correction Approval Order_File Approved_10_12_2026": "",
		"বিভাগীয় অনাপত্তি (NOC) প্রফেসর মোঃ আমিনুল হক":           "",
		"পাঠ্যপুস্তক মুদ্রণের পুনঃদরপত্র বিজ্ঞপ্তি":               "",
		"কর্মস্থল ত্যাগের অনুমতি সংক্রান্ত অফিস আদেশ":             "",
	} {
		kind, wanted := KindOf(title)
		if wanted != (want != "") || wanted && kind != want {
			t.Errorf("%s: want %q, got %q, %v", title, want, kind, wanted)
		}
	}
}

func TestLevelsAndYearComeFromTheTitle(t *testing.T) {
	if got := LevelsOf("২০২৭ সালের এইচএসসি পরীক্ষা"); !slices.Equal(got, []string{HSC}) {
		t.Fatalf("want hsc only, got %v", got)
	}
	if got := LevelsOf("SSC & HSC scholarship"); !slices.Equal(got, []string{SSC, HSC}) {
		t.Fatalf("want both, got %v", got)
	}
	if got := LevelsOf("মাধ্যমিক ও উচ্চ মাধ্যমিক শিক্ষা বোর্ডের বিজ্ঞপ্তি"); len(got) != 0 {
		t.Fatalf("want a board's own name to say no class, got %v", got)
	}
	if got := YearOf("২০২৬ সালের বিজ্ঞপ্তি, এসএসসি ২০২৭"); got != 2027 {
		t.Fatalf("want 2027, got %d", got)
	}
}
