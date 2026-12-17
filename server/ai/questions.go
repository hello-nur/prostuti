package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"time"
)

const rules = `Rules for EVERY question:
1. Every fact must match the NCTB textbook for this level exactly. If you are unsure about a fact, write a different question.
2. Exactly ONE option is correct, and the correct answer MUST be one of the 4 options. The other 3 options are plausible but definitely wrong.
3. Never use "all of the above", "none of the above" or "both".
4. No ambiguous, trick or opinion questions.
5. answer_text is the correct option copied exactly.
6. Before writing each question, solve it yourself and confirm the marked option is right and the others are wrong.
7. Never use LaTeX or backslashes. Write math with Unicode: ×, ·, θ, √, ², π, →.`

var styles = []string{
	"direct fact or definition",
	"numerical calculation with new numbers you choose (if the topic has no calculation, use an application question)",
	"application to a real-life or lab situation",
	"multi-statement board format: three statements i, ii, iii in the question, asking which are correct, with the four combinations as options",
	"cause and effect / why something happens",
	"comparison or difference between two ideas",
}

var difficulties = map[int]string{
	1: "easy, knowledge-level",
	2: "easy to medium",
	3: "board-exam standard (mix of knowledge, comprehension and application)",
	4: "hard, above board standard",
	5: "hard, admission-test standard with tricky but fair distractors",
}

type Draft struct {
	Question    string   `json:"q"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	AnswerText  string   `json:"answer_text"`
	Explanation string   `json:"explanation"`
}

type Brief struct {
	Subject    string
	Level      string
	Chapter    string
	Count      int
	Difficulty int
	Language   string   // bn or en
	Seen       []string // earlier questions of this chapter, to avoid repeats
	UserID     *int64
	BatchID    *int64
}

// Write asks the model for a list of new MCQs and keeps only ones whose answer is one of their options.
func (c *Client) Write(ctx context.Context, b Brief) ([]Draft, error) {
	language := `English, as in English-version NCTB textbooks. Multi-statement options are written "i and ii", "i and iii", "ii and iii", "i, ii and iii".`
	if b.Language == "bn" {
		language = `Bangla, exactly as in Bangla-medium NCTB textbooks and board question papers: use the textbook's Bangla terms (for example কোষ, not সেল; অঙ্গাণু, not অর্গানেল; প্রতিলিপন, not রেপ্লিকেশন), keep English only where the textbook does (symbols, units, formulas), and use short, natural board-style sentences. Multi-statement questions end with "নিচের কোনটি সঠিক?" and the options are "i ও ii", "i ও iii", "ii ও iii", "i, ii ও iii".`
	}

	var plan strings.Builder
	for i := range b.Count {
		fmt.Fprintf(&plan, "%d. %s\n", i+1, styles[(i+rand.IntN(len(styles)))%len(styles)])
	}

	seen := ""
	if len(b.Seen) > 0 {
		seen = "\nThese questions already exist. Do NOT repeat them or ask the same thing in other words:\n- " + strings.Join(b.Seen, "\n- ")
	}

	prompt := fmt.Sprintf(`Create exactly %d NEW %s multiple-choice questions for %s students, subject "%s", chapter "%s" only.
Language: %s
Use a different subtopic of the chapter for each question, in these styles, one per line:
%s
%s
Return JSON: {"questions": [{"q": "...", "options": ["...", "...", "...", "..."], "answer": 0, "answer_text": "...", "explanation": "1 to 3 sentences stating the fact that makes it correct"}]}. Options have no letter prefixes. Vary the position of the correct answer.%s
Variation code: %d.`,
		b.Count, difficulties[b.Difficulty], b.Level, b.Subject, b.Chapter, language, plan.String(), rules, seen, rand.IntN(1_000_000))

	text, err := c.JSON(ctx, Request{
		Purpose:     "write",
		UserID:      b.UserID,
		BatchID:     b.BatchID,
		System:      "You are an expert Bangladeshi teacher and board question setter for the NCTB curriculum. You write accurate, exam-style questions.",
		Prompt:      prompt,
		Temperature: 0.85,
		Reasoning:   "medium",
		Timeout:     90 * time.Second,
	}, func(text string) error {
		if len(parseDrafts(text)) == 0 {
			return errors.New("no usable questions in the answer")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var out []Draft
	for _, d := range parseDrafts(text) {
		if d, ok := consistent(d); ok {
			out = append(out, d)
		}
	}

	return out, nil
}

// Examine has a second model solve each draft on its own; only drafts whose key it confirms are returned.
func (c *Client) Examine(ctx context.Context, subject string, drafts []Draft, userID, batchID *int64) ([]Draft, error) {
	if len(drafts) == 0 {
		return nil, nil
	}

	type item struct {
		I       int      `json:"i"`
		Subject string   `json:"subject"`
		Q       string   `json:"q"`
		Options []string `json:"options"`
	}
	items := make([]item, len(drafts))
	for i, d := range drafts {
		items[i] = item{i, subject, d.Question, d.Options}
	}
	list, _ := json.Marshal(items)

	type verdict struct {
		I         int  `json:"i"`
		Correct   int  `json:"correct"`
		SubjectOK bool `json:"subject_ok"`
	}
	var verdicts []verdict

	_, err := c.JSON(ctx, Request{
		Purpose:     "examine",
		UserID:      userID,
		BatchID:     batchID,
		System:      "You are a strict Bangladesh education-board examiner and subject expert (NCTB curriculum). Students will learn from these answer keys, so a wrong key harms them: work carefully and be honest.",
		Prompt:      `Solve each MCQ below yourself, without assuming any answer is given. Return JSON {"results": [{"i": same number, "correct": 0-based index of the ONE correct option, or -1 if no option is correct, more than one could be argued correct, the question is factually wrong, or its wording is unclear, "subject_ok": true only if the question belongs to the given subject}]}.` + "\n" + string(list),
		Temperature: 0,
		Reasoning:   "medium",
		Timeout:     60 * time.Second,
	}, func(text string) error {
		var out struct {
			Results []verdict `json:"results"`
		}
		if err := decode(text, &out); err != nil {
			return err
		}
		if len(out.Results) == 0 {
			return errors.New("no verdicts")
		}
		verdicts = out.Results
		return nil
	})
	if err != nil {
		return nil, err
	}

	byIndex := map[int]verdict{}
	for _, v := range verdicts {
		byIndex[v.I] = v
	}

	var kept []Draft
	for i, d := range drafts {
		if v, ok := byIndex[i]; ok && v.SubjectOK && v.Correct == d.Answer {
			kept = append(kept, d)
		}
	}

	return kept, nil
}

func parseDrafts(text string) []Draft {
	var wrapped struct {
		Questions []Draft `json:"questions"`
	}
	if err := decode(text, &wrapped); err == nil && len(wrapped.Questions) > 0 {
		return wrapped.Questions
	}

	var list []Draft
	if err := decode(text, &list); err == nil {
		return list
	}

	return nil
}

var (
	letterPrefix = regexp.MustCompile(`^\s*\(?[A-Da-dকখগঘ][).:]\s+`)
	catchAll     = regexp.MustCompile(`(?i)(all|none) of (the )?above|উপরের সবগুলো|কোনোটিই নয়|উভয়`)
)

func consistent(d Draft) (Draft, bool) {
	d.Question = strings.TrimSpace(d.Question)
	if d.Question == "" || len(d.Options) != 4 || strings.Contains(d.Question, `\`) {
		return d, false
	}

	seen := map[string]bool{}
	for i, o := range d.Options {
		o = strings.TrimSpace(letterPrefix.ReplaceAllString(o, ""))
		if o == "" || seen[Normalize(o)] || catchAll.MatchString(o) || strings.Contains(o, `\`) {
			return d, false
		}
		seen[Normalize(o)] = true
		d.Options[i] = o
	}

	if text := Normalize(d.AnswerText); text != "" {
		found := -1
		for i, o := range d.Options {
			if Normalize(o) == text {
				found = i
			}
		}
		if found < 0 {
			return d, false
		}
		d.Answer = found
	}

	return d, d.Answer >= 0 && d.Answer <= 3
}

var punctuation = regexp.MustCompile(`[।.,;:!?'"“”‘’()\[\]{}]`)

func Normalize(s string) string {
	s = punctuation.ReplaceAllString(s, "")
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// decode reads the JSON in a model's answer, mending what models often get wrong: words around it, and raw line breaks or stray backslashes inside strings.
func decode(text string, v any) error {
	text = stripFence(text)
	if err := json.Unmarshal([]byte(text), v); err == nil {
		return nil
	}

	return json.Unmarshal([]byte(mendStrings(text)), v)
}

func stripFence(text string) string {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSpace(strings.TrimSuffix(text, "```"))

	start, end := strings.IndexAny(text, "{["), strings.LastIndexAny(text, "}]")
	if start >= 0 && end > start {
		text = text[start : end+1]
	}

	return text
}

// mendStrings escapes raw control characters and lone backslashes inside JSON strings, which strict parsers reject.
func mendStrings(text string) string {
	var b strings.Builder
	inString := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case !inString:
			inString = c == '"'
			b.WriteByte(c)
		case c == '"':
			inString = false
			b.WriteByte(c)
		case c == '\\' && i+1 < len(text) && strings.IndexByte(`"\/bfnrtu`, text[i+1]) >= 0:
			b.WriteByte(c)
			b.WriteByte(text[i+1])
			i++
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		default:
			b.WriteByte(c)
		}
	}

	return b.String()
}
