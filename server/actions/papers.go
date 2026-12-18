package actions

import (
	"regexp"
	"strconv"
	"strings"
)

// PaperQuestion is one MCQ read from a pasted past paper, for the reviewer to check before it is saved.
type PaperQuestion struct {
	Number      int      `json:"number"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
	Problems    []string `json:"problems"`
}

var (
	bnDigits      = strings.NewReplacer("০", "0", "১", "1", "২", "2", "৩", "3", "৪", "4", "৫", "5", "৬", "6", "৭", "7", "৮", "8", "৯", "9")
	questionStart = regexp.MustCompile(`^\s*(?:(?i:q(?:uestion)?|প্রশ্ন)\s*[.:\-]?\s*)?(\d{1,3})\s*[.)।:\-]\s*(\S.*)$`)
	answerLine    = regexp.MustCompile(`^\s*(?i:ans(?:wer)?|correct(?:\s+answer)?|সঠিক\s*উত্তর|উত্তর|উঃ)\s*[:.\-=)।]*\s*(.*)$`)
	explainLine   = regexp.MustCompile(`^\s*(?i:explanation|exp|ব্যাখ্যা)\s*[:.\-)।]+\s*(.*)$`)
	keyHeading    = regexp.MustCompile(`^\s*(?i:answer\s*key|answers|উত্তরমালা|উত্তর\s*সংকেত|সমাধান)\s*[:.\-]*\s*$`)
	keyPair       = regexp.MustCompile(`(\d{1,3})\s*[.)\-:।]?\s*\(?([a-dA-Dকখগঘ])\)?`)
	correctMark   = regexp.MustCompile(`\s*[*✓✔]\s*$|^\s*[*✓✔]\s*`)
)

// Option markers in both scripts: (a) a) a. A. (ক) ক) ক. ক।
var markers = [2][4]*regexp.Regexp{
	{marker("a"), marker("b"), marker("c"), marker("d")},
	{marker("ক"), marker("খ"), marker("গ"), marker("ঘ")},
}

func marker(letter string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|\s)\(?` + letter + `\s*[).।:]\s*`)
}

// ParsePaper splits a pasted past paper into numbered MCQs with their options, answers and explanations. Answers can sit under
// each question ("Ans: b", "উত্তর: খ"), be marked with * or ✓ on the right option, or come in an answer key at the end.
func ParsePaper(text string) []PaperQuestion {
	text = bnDigits.Replace(strings.ReplaceAll(text, "\r", ""))

	var blocks [][]string
	var numbers []int
	keys := map[int]int{}
	inKey := false
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if keyHeading.MatchString(line) {
			inKey = true
			continue
		}
		if pairs := answerKey(line, inKey); pairs != nil {
			for n, c := range pairs {
				keys[n] = c
			}
			continue
		}
		if m := questionStart.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			blocks = append(blocks, []string{m[2]})
			numbers = append(numbers, n)
			continue
		}
		if len(blocks) > 0 {
			blocks[len(blocks)-1] = append(blocks[len(blocks)-1], line)
		}
	}

	out := make([]PaperQuestion, 0, len(blocks))
	for i, lines := range blocks {
		q := parseBlock(numbers[i], lines)
		if c, ok := keys[q.Number]; ok && q.Correct < 0 {
			q.Correct = c
		}
		q.check()
		out = append(out, q)
	}

	return out
}

// answerKey reads a line such as "1. b  2. c  3-a" as answers. Outside an answer-key section a line counts only when it holds
// two or more answers and nothing else, so a question line is never taken for a key.
func answerKey(line string, inKey bool) map[int]int {
	matches := keyPair.FindAllStringSubmatch(line, -1)
	if len(matches) == 0 {
		return nil
	}
	rest := strings.Trim(keyPair.ReplaceAllString(line, ""), " \t,;|/")
	if rest != "" || (!inKey && len(matches) < 2) {
		return nil
	}

	pairs := map[int]int{}
	for _, m := range matches {
		n, _ := strconv.Atoi(m[1])
		pairs[n] = letterIndex(m[2])
	}

	return pairs
}

func parseBlock(number int, lines []string) PaperQuestion {
	q := PaperQuestion{Number: number, Correct: -1, Options: []string{}}

	var body []string
	for _, line := range lines {
		if m := explainLine.FindStringSubmatch(line); m != nil {
			q.Explanation = strings.TrimSpace(m[1])
			continue
		}
		if m := answerLine.FindStringSubmatch(line); m != nil && answerValue(m[1]) >= 0 {
			q.Correct = answerValue(m[1])
			continue
		}
		body = append(body, strings.TrimSpace(line))
	}
	text := strings.Join(body, "\n")

	q.Stem, q.Options = splitOptions(text)
	for i, opt := range q.Options {
		if correctMark.MatchString(opt) {
			q.Options[i] = strings.TrimSpace(correctMark.ReplaceAllString(opt, ""))
			if q.Correct < 0 {
				q.Correct = i
			}
		}
	}

	return q
}

// splitOptions finds the four option markers in order, in either script, and cuts the text at them.
func splitOptions(text string) (string, []string) {
	for _, set := range markers {
		var cuts [][2]int
		from := 0
		for _, re := range set {
			loc := re.FindStringIndex(text[from:])
			if loc == nil {
				break
			}
			cuts = append(cuts, [2]int{from + loc[0], from + loc[1]})
			from += loc[1]
		}
		if len(cuts) < 2 {
			continue
		}

		stem := strings.TrimSpace(text[:cuts[0][0]])
		options := make([]string, len(cuts))
		for i, c := range cuts {
			end := len(text)
			if i+1 < len(cuts) {
				end = cuts[i+1][0]
			}
			options[i] = strings.Join(strings.Fields(text[c[1]:end]), " ")
		}

		return stem, options
	}

	return strings.TrimSpace(text), nil
}

func answerValue(s string) int {
	s = strings.TrimSpace(strings.Trim(strings.TrimSpace(s), "()[]"))
	if s == "" {
		return -1
	}
	if n, err := strconv.Atoi(s[:1]); err == nil && n >= 1 && n <= 4 && (len(s) == 1 || !isDigit(s[1])) {
		return n - 1
	}
	first := []rune(s)[0]
	rest := strings.TrimLeft(string([]rune(s)[1:]), " ")
	// "b) Dhaka" and "খ" are answers; a word that only starts with a letter, such as "Dhaka", is not.
	if rest != "" && !strings.ContainsAny(rest[:1], ").।:,") {
		return -1
	}

	return letterIndex(string(first))
}

func letterIndex(s string) int {
	switch strings.ToLower(s) {
	case "a", "ক":
		return 0
	case "b", "খ":
		return 1
	case "c", "গ":
		return 2
	case "d", "ঘ":
		return 3
	}

	return -1
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func (q *PaperQuestion) check() {
	q.Problems = []string{}
	if q.Stem == "" {
		q.Problems = append(q.Problems, "No question text was found.")
	}
	if len(q.Options) != 4 {
		q.Problems = append(q.Problems, "Found "+strconv.Itoa(len(q.Options))+" options instead of 4.")
	}
	for len(q.Options) < 4 {
		q.Options = append(q.Options, "")
	}
	if len(q.Options) > 4 {
		q.Options = q.Options[:4]
	}
	if q.Correct < 0 || q.Correct > 3 {
		q.Correct = -1
		q.Problems = append(q.Problems, "No answer was found: pick the correct option.")
	}
}
