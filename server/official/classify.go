package official

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Kinds of official items.
const (
	Notice   = "notice"
	Routine  = "routine"
	Question = "question"
)

var Kinds = []string{Notice, Routine, Question}

// Levels an item can be about; none means every student.
const (
	SSC = "ssc"
	HSC = "hsc"
)

func words(list ...string) []string {
	for i, w := range list {
		list[i] = strings.ToLower(Clean(w))
	}

	return list
}

var (
	// staffOnly are office matters, and lists that name people, which do not belong on a students' page.
	staffOnly = words("নাম সংশোধন", "বয়স সংশোধন", "name correction", "age correction", "correction approval", "অনাপত্তি", "(noc)", " noc ",
		"পাসপোর্ট", "passport", "দরপত্র", "tender", "নিলাম", "কমিটি", "পরিদর্শন", "পরিদর্শক", "কারণ দর্শা", "শোকজ", "কর্মকর্তা", "কর্মচারী",
		"প্রধান শিক্ষক", "শিক্ষকগণ", "পরীক্ষক", "কেন্দ্র সচিব", "কেন্দ্রসচিব", "প্রত্যবেক্ষক", "অব্যাহতি", "অতিরিক্ত সময়", "শ্রুতিলেখক", "বদলি", "অফিস আদেশ",
		"পাঠদানের অনুমতি", "স্বীকৃতি", "মুদ্রণ", "উত্তরপত্র", "ছাড়পত্র", "বিটিসি", "ভর্তি বাতিল", "রেজিস্ট্রেশন বাতিল", "সম্মানী", "মডারে", "প্রশ্নপ্রণেতা",
		"প্রশ্ন প্রণেতা", "ট্রেজারি", "বিল ", "নিয়োগ", "এপিএ", "শুদ্ধাচার", "সিটিজেন", "ক্রয় ", "লাইট", "ব্যবহারিক নম্বর", "মামলা", "তদন্ত", "জনাব", "প্রফেসর", "অধ্যাপক", "ভিসা", "visa",
		"objection", "প্রণয়ন", "ট্রাঙ্ক", "ট্রাংক", "ওএমআর", "সেট কোড", "শ্রুতি লেখক", "সম্পন্ন ০", "সম্পন্ন পরীক্ষার্থী", "পরীক্ষার্থীদের নাম", "প্রশ্নব্যাংক", "প্রশ্ন ব্যাংক", "প্রণেতা", "পরিশোধন", "প্রশিক্ষণ", "কর্মশালা")
	examTime  = words("সময়সূচি", "সময়সূচী", "সময় সূচি", "সময় সূচী", "রুটিন", "routine", "time table", "timetable", "exam schedule")
	handOut   = words("ট্রান্সক্রিপ্ট", "সনদ", "নম্বরপত্র", "বিতরণ", "transcript", "certificate")
	papers    = words("নমুনা উত্তর", "rubric", "নমুনা প্রশ্ন", "প্রশ্ন কাঠামো", "প্রশ্নপত্রের কাঠামো", "question paper", "sample question", "model question")
	paperWord = words("প্রশ্নপত্র")
	// aPaper is a title that ends by naming a question paper. Anywhere else the word is about handling papers at centres.
	aPaper    = regexp.MustCompile(Clean("প্রশ্নপত্র") + `[\s\d০-৯()।.:–-]*$`)
	forPupils = words("পরীক্ষা", "ফরম পূরণ", "ফরমপূরণ", "ফরম পুরণ", "ফলাফল", "নিরীক্ষণ", "সিলেবাস", "পাঠ্যসূচি", "পাঠ্যসূচী", "নম্বর বিভাজন", "মানবণ্টন",
		"মানবন্টন", "মান বণ্টন", "মান বন্টন", "রেজিস্ট্রেশন", "ভর্তি", "বৃত্তি", "ট্রান্সক্রিপ্ট", "সনদ", "প্রবেশপত্র", "শিক্ষার্থী", "ছাত্র", "পাঠ্যপুস্তক",
		"exam", "result", "form fill", "registration", "admission", "scholarship", "syllabus", "transcript", "certificate", "admit card", "student")
	sscWords = words("এসএসসি", "এস.এস.সি", "এস এস সি", "ssc", "s.s.c", "দাখিল", "dakhil", "নবম", "দশম")
	hscWords = words("এইচএসসি", "এইচ.এস.সি", "এইচ এস সি", "hsc", "h.s.c", "আলিম", "একাদশ", "দ্বাদশ", "উচ্চ মাধ্যমিক", "উচ্চমাধ্যমিক")
	fullYear = regexp.MustCompile(`20\d{2}`)
)

// boardNames is what the boards call themselves, which says nothing about the class a notice is for.
var boardNames = strings.NewReplacer(Clean("মাধ্যমিক ও উচ্চ মাধ্যমিক শিক্ষা বোর্ড"), "", Clean("মাধ্যমিক ও উচ্চমাধ্যমিক শিক্ষা বোর্ড"), "")

// GuidePattern finds marking guides by their title. It works in Go and, without regard to case, in PostgreSQL.
const GuidePattern = "rubric|নমুনা উত্তর"

var guide = regexp.MustCompile("(?i)" + GuidePattern)

// IsGuide reports whether a title names a marking guide or sample answers, which boards write for their examiners.
func IsGuide(title string) bool { return guide.MatchString(Clean(title)) }

func plain(title string) string { return strings.ToLower(boardNames.Replace(Clean(title))) }

func has(title string, list []string) bool {
	return slices.ContainsFunc(list, func(w string) bool { return strings.Contains(title, w) })
}

// KindOf says what an item is from its title, and whether a student would want it at all.
func KindOf(title string) (kind string, wanted bool) {
	t := " " + plain(title) + " "
	switch {
	case has(t, staffOnly):
		return "", false
	case has(t, papers) || aPaper.MatchString(t):
		return Question, true
	case has(t, paperWord):
		return "", false
	case has(t, examTime) && !has(t, handOut):
		return Routine, true
	}

	return Notice, has(t, forPupils)
}

// LevelsOf lists the levels a title names.
func LevelsOf(title string) []string {
	t := plain(title)
	levels := []string{}
	if has(t, sscWords) {
		levels = append(levels, SSC)
	}
	if has(t, hscWords) {
		levels = append(levels, HSC)
	}

	return levels
}

// YearOf is the latest year a title names, or 0.
func YearOf(title string) int {
	year := 0
	for _, m := range fullYear.FindAllString(banglaDigits.Replace(title), -1) {
		n, _ := strconv.Atoi(m)
		year = max(year, n)
	}

	return year
}
