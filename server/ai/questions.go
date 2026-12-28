package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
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
7. Never use LaTeX or backslashes. Write math with Unicode: ×, ·, θ, √, ², π, →.
8. Ask first about the ideas of the chapter that board and admission exams in Bangladesh ask most, not side details.
9. These are new questions. Never write that one came in an exam, and never name a board or an exam year as its source.
10. Test the subject itself. Sums, averages or percentages about words, letters or surveys are arithmetic, not language or social studies.
11. Use only terms that the subject's own textbook uses, in the textbook's meaning.
12. explanation has 2 or 3 short sentences: why the answer is right, with the working of a calculation; then why the most tempting wrong option is wrong, or the rule or fact to remember. Name an option by its words, never by its letter or place.`

var styles = []string{
	"direct fact or definition",
	"application to a real-life or lab situation",
	"multi-statement board format: three statements i, ii, iii in the question, asking which are correct, with the four combinations as options",
	"cause and effect / why something happens",
	"comparison or difference between two ideas",
}

// sums is a style only for subjects whose papers ask for calculations: elsewhere the AI makes up arithmetic about words.
const sums = "numerical calculation with new numbers you choose (if the topic has no calculation, use an application question)"

// difficulties say what a question of each level asks of the student. The names are the ones students pick from.
var difficulties = map[int]string{
	1: "VERY EASY: recall of one basic term, fact or unit that every student of the chapter knows. One step, no calculation beyond a single simple operation",
	2: "EASY: one idea of the chapter understood, or one formula used directly with friendly numbers",
	3: "MEDIUM, the standard of a board exam: apply an idea to a new case, or a calculation of two steps",
	4: "HARD, above a board exam: join two ideas of the chapter, or a calculation of three or more steps. A question that only asks for a definition or a fact is NOT hard",
	5: "VERY HARD, the standard of a competitive admission test: several ideas or steps together, a special case or a common misconception, and wrong options that are the results of typical mistakes. A question that asks for a definition, a name or a single fact is NOT allowed",
}

// hardStyles replace the styles that only ask for a fact, for the two hardest levels.
var hardStyles = []string{
	"a case that needs two ideas of the chapter together",
	"multi-statement board format: three statements i, ii, iii in the question that need reasoning, asking which are correct, with the four combinations as options",
	"what changes, and by how much or why, when one condition of a situation changes",
	"a situation in which a common misconception gives a tempting wrong answer",
	"comparison of two cases that must both be worked out",
}

const hardSums = "a problem of several steps, with numbers you choose that work out cleanly"

type Draft struct {
	Question    string   `json:"q"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	AnswerText  string   `json:"answer_text"`
	Explanation string   `json:"explanation"`
	// Topic is the place, from 1, of the brief's topic this question is about, or 0.
	Topic int `json:"topic"`
}

type Brief struct {
	Subject    string
	Level      string
	Chapter    string
	Count      int
	Difficulty int
	Language   string // bn or en
	// AnyLanguage is for subjects such as English, whose questions may be in another language than the student's.
	AnyLanguage bool
	// Facts is a part of the chapter's own text to ask about, when it has one.
	Facts string
	// Topics are what board papers asked from this chapter, the most asked first. Questions are written on them first.
	Topics []string
	// Focus is what staff asked the questions to be like: FocusPast, FocusImportant, FocusMost, or FocusMixed or "" for no
	// wish. YearFrom and YearTo are the exam years to follow, 0 for any.
	Focus            string
	YearFrom, YearTo int
	// Part is the place of this call among several for the same chapter, so that each asks about something else.
	Part int
	// Careful has the best model check the drafts even when that means waiting for its rate limit. Weaker ones pass wrong facts.
	Careful bool
	Seen    []string // earlier questions of this chapter, to avoid repeats
	UserID  *int64
	BatchID *int64
}

// parts of a chapter that calls made side by side ask about.
var chapterParts = []string{"the first third", "the last third", "the middle third"}

const (
	FocusMixed     = "mixed"
	FocusPast      = "past"
	FocusImportant = "important"
	FocusMost      = "most"
)

// wish says which ideas of the chapter to ask about, or "" when staff have no wish.
func (b Brief) wish() string {
	years := ""
	switch {
	case b.YearFrom > 0 && b.YearFrom == b.YearTo:
		years = fmt.Sprintf(" in %d", b.YearFrom)
	case b.YearFrom > 0:
		years = fmt.Sprintf(" from %d to %d", b.YearFrom, b.YearTo)
	}
	switch b.Focus {
	case FocusPast:
		return "Follow the topics, the style and the balance of the real papers of these students' exam" + years + ", but write new questions."
	case FocusImportant:
		return "Ask only about ideas of the chapter that the real exam papers for these students asked often" + years + "."
	case FocusMost:
		return "Ask only about the few most important ideas of the chapter, the ones the real exam papers for these students asked again and again" + years + ". Ask about each from several sides, and leave out everything that is rarely asked."
	}

	return ""
}

// reasoning is more for hard questions, which must be worked out; easy ones come quicker with less.
func (b Brief) reasoning() string {
	if b.Difficulty >= 4 {
		return "medium"
	}

	return "low"
}

// Write asks the model for a list of new MCQs and keeps only ones whose answer is one of their options.
func (c *Client) Write(ctx context.Context, b Brief) ([]Draft, error) {
	language := `English, as in English-version NCTB textbooks. Multi-statement options are written "i and ii", "i and iii", "ii and iii", "i, ii and iii".`
	if b.Language == "bn" {
		language = `Bangla, exactly as in Bangla-medium NCTB textbooks and board question papers: use the textbook's Bangla terms (for example কোষ, not সেল; অঙ্গাণু, not অর্গানেল; প্রতিলিপন, not রেপ্লিকেশন), keep English only where the textbook does (symbols, units, formulas), and use short, natural board-style sentences. Multi-statement questions end with "নিচের কোনটি সঠিক?" and the options are "i ও ii", "i ও iii", "ii ও iii", "i, ii ও iii".`
	}

	kinds := styles
	if b.Difficulty >= 4 {
		kinds = hardStyles
	}
	if calculates.MatchString(b.Subject) {
		if b.Difficulty >= 4 {
			kinds = append(slices.Clone(kinds), hardSums)
		} else {
			kinds = append(slices.Clone(kinds), sums)
		}
	}
	var plan strings.Builder
	first := rand.IntN(len(kinds))
	for i := range b.Count {
		fmt.Fprintf(&plan, "%d. %s\n", i+1, kinds[(i+first)%len(kinds)])
	}

	about := "Use a different subtopic of the chapter for each question, mostly from " + chapterParts[b.Part%len(chapterParts)] + " of the chapter."
	wish := b.wish()
	if b.Focus == FocusImportant || b.Focus == FocusMost {
		// These ideas may all be in one part of the chapter.
		about = ""
	}
	if b.Facts != "" {
		about = "Ask about a different idea of this part of the chapter each time. Take facts and terms from it, never its sentences, and never mention the text:\n<<<\n" + b.Facts + "\n>>>"
	}
	about = strings.TrimSpace(wish + "\n" + about)
	schema, topicField := draftSchema, ""
	if len(b.Topics) > 0 {
		schema, topicField = topicSchema, `, "topic": 1`
		about += "\nReal board papers asked these topics of the chapter, the most asked first. Write one question on each, in this order, and only then on others. topic is the number of the topic the question is about, or 0 for none of them:\n"
		for i, t := range b.Topics {
			about += fmt.Sprintf("%d. %s\n", i+1, t)
		}
	}
	seen := ""
	if len(b.Seen) > 0 {
		seen = "\nThese questions already exist. Do NOT repeat them or ask the same thing in other words:\n- " + strings.Join(b.Seen, "\n- ")
	}

	prompt := fmt.Sprintf(`Create exactly %d NEW multiple-choice questions for %s students, subject "%s", chapter "%s" only. Every question must belong to this subject and this chapter.
Difficulty of EVERY question: %s.
Language: %s
%s
Styles, one per question:
%s
%s
Return JSON: {"questions": [{"q": "...", "options": ["...", "...", "...", "..."], "answer": 0, "answer_text": "...", "explanation": "..."%s}]}. answer is the 0-based place of the correct option. Options have no letter prefixes. Vary the position of the correct answer. Before you finish, count the questions: there must be %d.%s
Variation code: %d.`,
		b.Count, b.Level, b.Subject, b.Chapter, difficulties[b.Difficulty], language, about, plan.String(), rules, topicField, b.Count, seen, rand.IntN(1_000_000))

	text, err := c.JSON(ctx, Request{
		Purpose:     "write",
		UserID:      b.UserID,
		BatchID:     b.BatchID,
		System:      "You are an expert Bangladeshi teacher and board question setter for the NCTB curriculum. You write accurate, exam-style questions at exactly the difficulty asked for.",
		Prompt:      prompt,
		Schema:      schema,
		Temperature: 0.7,
		Reasoning:   b.reasoning(),
		Timeout:     60 * time.Second,
		MaxTokens:   3800,
	}, func(text string) error {
		if len(b.usable(parseDrafts(text))) == 0 {
			return errors.New("no usable questions in the answer")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return b.usable(parseDrafts(text)), nil
}

// claimsSource finds a board named with a year, such as "Dhaka Board 2023" or [ঢাকা বোর্ড '২৩]. The AI cannot know where
// a question came, so a student would be misled.
var claimsSource = regexp.MustCompile(`(?i)(\bboard|\bB\.|বোর্ড|বো\.)[\s,:'’‘–-]*(19|20|১৯|২০)?[0-9০-৯]{2}([^0-9০-৯]|$)`)

// usable keeps the complete drafts that are in the language asked for and claim no past exam as their source.
func (b Brief) usable(drafts []Draft) []Draft {
	var out []Draft
	for _, d := range drafts {
		d, ok := consistent(d)
		if ok && !claimsSource.MatchString(d.Question+"\n"+d.Explanation) && (b.AnyLanguage || b.inLanguage(d)) {
			out = append(out, d)
		}
	}

	return out
}

// Verdict is the examiner's own solution of one draft.
type Verdict struct {
	I         int  `json:"i"`
	Correct   int  `json:"correct"`
	SubjectOK bool `json:"subject_ok"`
	// Level is how hard the examiner finds it, 1 to 5, or 0 when it did not say.
	Level int `json:"level"`
	// TopicOK is false for a draft that is not about the topic it says it is.
	TopicOK bool `json:"topic_ok"`
	// Repeats is true for a draft that asks the same thing as a question that exists or an earlier draft.
	Repeats bool `json:"repeats"`
}

// englishSentence is an option written in English words, not a formula, a unit or a scientific name of two words.
var englishSentence = regexp.MustCompile(`(?:[A-Za-z]{2,}[ ,]+){2,}[A-Za-z]{2,}`)

func (b Brief) inLanguage(d Draft) bool {
	bangla := b.Language == "bn"
	if banglaLetters.MatchString(d.Question) != bangla {
		return false
	}

	return !slices.ContainsFunc(d.Options, func(o string) bool {
		if bangla {
			return !banglaLetters.MatchString(o) && englishSentence.MatchString(o)
		}
		return banglaLetters.MatchString(o)
	})
}

// Examine has the AI solve each draft without seeing its key; only drafts whose key it confirms, and which are about as
// hard as asked, are returned.
func (c *Client) Examine(ctx context.Context, b Brief, drafts []Draft) ([]Draft, error) {
	verdicts, err := c.Solve(ctx, b, drafts)
	if err != nil {
		return nil, err
	}

	byIndex := map[int]Verdict{}
	for _, v := range verdicts {
		byIndex[v.I] = v
	}

	var kept []Draft
	for i, d := range drafts {
		if v, ok := byIndex[i]; ok && v.SubjectOK && !v.Repeats && v.Correct == d.Answer && b.levelFits(v.Level) {
			if !v.TopicOK {
				d.Topic = 0
			}
			kept = append(kept, d)
		}
	}

	return kept, nil
}

// Solve asks the AI for its own answer to each draft, and how hard it was.
func (c *Client) Solve(ctx context.Context, b Brief, drafts []Draft) ([]Verdict, error) {
	if len(drafts) == 0 {
		return nil, nil
	}

	type item struct {
		I       int      `json:"i"`
		Q       string   `json:"q"`
		Options []string `json:"options"`
		Topic   string   `json:"topic,omitempty"`
	}
	items := make([]item, len(drafts))
	for i, d := range drafts {
		items[i] = item{i, d.Question, d.Options, ""}
		if d.Topic > 0 && d.Topic <= len(b.Topics) {
			items[i].Topic = b.Topics[d.Topic-1]
		}
	}
	list, _ := json.Marshal(items)
	existing := ""
	if len(b.Seen) > 0 {
		existing = "\nQuestions that exist already:\n- " + strings.Join(b.Seen, "\n- ") + "\n"
	}

	var verdicts []Verdict

	_, err := c.JSON(ctx, Request{
		Purpose: "examine",
		UserID:  b.UserID,
		BatchID: b.BatchID,
		System:  "You are a strict Bangladesh education-board examiner and subject expert (NCTB curriculum). Students will learn from these answer keys, so a wrong key harms them: work carefully and be honest.",
		Prompt: fmt.Sprintf(`Solve each MCQ below yourself, without assuming any answer is given. They are meant for %s students, subject "%s", chapter "%s".
Return JSON {"results": [{"i": same number, "correct": 0-based index of the ONE correct option, or -1 if no option is correct, more than one could be argued correct, the question or its idea is factually wrong, it uses a term in a meaning the textbook does not give it, its wording is unclear, or you are not sure, "subject_ok": true only if the question belongs to the given subject, "level": how hard it is for these students, from 1 (recall of a basic fact) through 3 (board exam) to 5 (competitive admission test), "repeats": true if it asks for the same fact or idea as a question that exists already or an earlier one in this list, even in other words, "topic_ok": true if the question has a topic and tests exactly that topic, otherwise false}]}, one entry for each question.
%s
%s`, b.Level, b.Subject, b.Chapter, existing, list),
		Schema:      verdictSchema,
		Temperature: 0,
		Reasoning:   "medium",
		Timeout:     45 * time.Second,
		MaxTokens:   3000,
		Careful:     b.Careful,
	}, func(text string) error {
		var out struct {
			Results []Verdict `json:"results"`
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

	return verdicts, err
}

// levelFits turns down only clear misses, because judging difficulty is never exact: AI examiners rate even long
// problems low, so for a hard set only plain recall is too easy.
func (b Brief) levelFits(level int) bool {
	switch {
	case level == 0 || b.Difficulty == 0:
		return true
	case b.Difficulty >= 4:
		return level >= 2
	default:
		return level <= b.Difficulty+1
	}
}

// Schemas hold models that can to the exact fields.
var (
	draftSchema = object(map[string]any{"questions": list(object(map[string]any{
		"q": kind("string"), "options": list(kind("string")), "answer": kind("integer"),
		"answer_text": kind("string"), "explanation": kind("string"),
	}))})
	topicSchema = object(map[string]any{"questions": list(object(map[string]any{
		"q": kind("string"), "options": list(kind("string")), "answer": kind("integer"),
		"answer_text": kind("string"), "explanation": kind("string"), "topic": kind("integer"),
	}))})
	verdictSchema = object(map[string]any{"results": list(object(map[string]any{
		"i": kind("integer"), "correct": kind("integer"), "subject_ok": kind("boolean"), "level": kind("integer"), "repeats": kind("boolean"), "topic_ok": kind("boolean"),
	}))})
)

func kind(name string) map[string]any { return map[string]any{"type": name} }

func list(items map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}

func object(properties map[string]any) map[string]any {
	required := make([]string, 0, len(properties))
	for name := range properties {
		required = append(required, name)
	}
	slices.Sort(required)

	return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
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

	// An answer cut off at its longest length still has whole questions before the cut.
	if end := strings.LastIndex(text, "},"); end > 0 {
		if err := decode(text[:end+1]+"]}", &wrapped); err == nil {
			return wrapped.Questions
		}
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
