package models

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/model"
)

// PastExam is a real exam that a question came in, such as Dhaka board 2023 or RU A unit 2021. Students see it as a badge.
type PastExam struct {
	Exam        string  `json:"exam"`
	Board       *string `json:"board"`
	Institution *string `json:"institution"`
	Unit        *string `json:"unit"`
	Year        *int    `json:"year"`
}

// PastExams are the exams a question came in, from sources loaded with ShownSources. A question the AI wrote came in
// none, whatever was typed in the editor.
func (q *Question) PastExams() []PastExam {
	if q.Origin == FromAI {
		return nil
	}
	var out []PastExam
	for _, s := range q.Sources {
		out = append(out, PastExam{s.Exam, s.Board, shortInstitution(s.Institution), s.Unit, s.Year})
	}

	return out
}

// Badge names the exam in English, such as "RU-2021 · A unit" or "SSC · Dhaka Board 2023". PastExamBadges.tsx and the app's
// pastExam write the same in both languages.
func (e PastExam) Badge() string {
	year := ""
	if e.Year != nil {
		year = strconv.Itoa(*e.Year)
	}
	if e.Board != nil {
		return e.Exam + " · " + *e.Board + " Board " + year
	}
	name := e.Exam
	if e.Institution != nil {
		name = *e.Institution
	}
	name += "-" + year
	if e.Unit != nil {
		name += " · " + *e.Unit
		if !strings.Contains(strings.ToLower(*e.Unit), "unit") {
			name += " unit"
		}
	}
	if e.Exam == "Test exam" {
		name = e.Exam + " · " + name
	}

	return name
}

// ShownSources keeps the sources students may see, the newest first.
func ShownSources(q *model.Builder[QuestionSource]) *model.Builder[QuestionSource] {
	return q.WhereRaw(ShownSourceSQL).OrderByDesc("year").OrderBy("id")
}

// shortNames are the short names students know universities by, for sources typed with the full name.
var shortNames = map[string]string{
	"dhaka university": "DU", "rajshahi university": "RU", "chittagong university": "CU", "chattogram university": "CU",
	"jahangirnagar university": "JU", "jagannath university": "JnU", "khulna university": "KU", "barishal university": "BU",
	"comilla university": "CoU", "cumilla university": "CoU", "islamic university": "IU",
	"bangladesh university of professionals":              "BUP",
	"bangladesh agricultural university":                  "BAU",
	"bangladesh university of engineering and technology": "BUET",
	"rajshahi university of engineering and technology":   "RUET",
	"khulna university of engineering and technology":     "KUET",
	"chittagong university of engineering and technology": "CUET",
	"shahjalal university of science and technology":      "SUST",
}

func shortInstitution(name *string) *string {
	if name == nil {
		return nil
	}
	key := strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(*name, "&", " and ")), " "))
	if place, ok := strings.CutPrefix(key, "university of "); ok {
		key = place + " university"
	}
	if short, ok := shortNames[key]; ok {
		return &short
	}

	return name
}

// tagBoards are the boards as guide books shorten them after a question, such as [D.B-19].
var tagBoards = map[string]string{
	"D": "Dhaka", "R": "Rajshahi", "C": "Cumilla", "J": "Jashore", "Ch": "Chattogram", "Ctg": "Chattogram",
	"B": "Barishal", "S": "Sylhet", "Di": "Dinajpur", "M": "Mymensingh",
}

var (
	boardTags = regexp.MustCompile(`\s*\[((?:[A-Z][a-z]{0,2}\.B-\d{2})(?:\s*,\s*[A-Z][a-z]{0,2}\.B-\d{2})*)\]\s*$`)
	boardTag  = regexp.MustCompile(`([A-Z][a-z]{0,2})\.B-(\d{2})`)
)

// CutBoardTags takes the board exams a guide book noted at the end of a question, such as [R.B-21,D.B-15], off its text.
// The subject's code tells SSC from HSC. A text with a note it cannot read in full stays as it is.
func CutBoardTags(subject, stem string) (string, []QuestionSource) {
	exam := ""
	switch {
	case strings.HasPrefix(subject, "ssc_"):
		exam = "SSC"
	case strings.HasPrefix(subject, "hsc_"):
		exam = "HSC"
	}
	found := boardTags.FindStringSubmatchIndex(stem)
	if exam == "" || found == nil || found[0] == 0 {
		return stem, nil
	}
	var sources []QuestionSource
	for _, m := range boardTag.FindAllStringSubmatch(stem[found[2]:found[3]], -1) {
		board, ok := tagBoards[m[1]]
		if !ok {
			return stem, nil
		}
		year, _ := strconv.Atoi(m[2])
		year += 2000
		if !slices.ContainsFunc(sources, func(s QuestionSource) bool { return *s.Board == board && *s.Year == year }) {
			sources = append(sources, QuestionSource{Exam: exam, Board: &board, Year: &year})
		}
	}

	return stem[:found[0]], sources
}
