package ai

import (
	"cmp"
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

// Purposes of the calls that fill chapter pools, kept apart from other question writing so their cost can be measured.
const (
	PoolWrite   = "pool-write"
	PoolExamine = "pool-examine"
	PoolRead    = "pool-read"
	PackCheck   = "pack-check"
	PackExplain = "pack-explain"
)

// PoolBrief asks for new questions about one part of a chapter.
type PoolBrief struct {
	Subject string
	Level   string
	Chapter string
	// Facts is the part of the chapter to ask about; empty when the chapter has no saved text.
	Facts string
	Count int
	// Both writes the question in Bangla and English; otherwise only in Only, bn or en.
	Both    bool
	Only    string
	Seen    []string
	BatchID *int64
}

// PoolMCQ is a multiple-choice question in one or both versions, sharing one answer.
type PoolMCQ struct {
	// Source is the sentence of the chapter's text that proves the answer.
	Source     string       `json:"source"`
	Bn         QuestionText `json:"bn"`
	En         QuestionText `json:"en"`
	Answer     int          `json:"answer"`
	Difficulty int          `json:"difficulty"`
}

// PoolCQ is a creative question in one or both versions.
type PoolCQ struct {
	Bn         QuestionText `json:"bn"`
	En         QuestionText `json:"en"`
	Difficulty int          `json:"difficulty"`
}

const poolRules = `Rules for EVERY question:
1. Every fact must match the NCTB textbook for this level. If you are unsure about a fact, ask about something else.
2. Write your own sentences and situations. Never copy a sentence, an exercise or a stem from the textbook or a past paper.
3. A question must make sense alone: never mention "the text", "the passage", "the chapter", a figure or a page.
4. Never use LaTeX or backslashes. Write math with Unicode: ×, ·, θ, √, ², π, →.
5. Bangla is the main version: think and write it first, exactly in the terms the Bangla textbook uses (কোষ not সেল, কোষপ্রাচীর not সেল ওয়াল, অঙ্গাণু not অর্গানেল, পর্দা or ঝিল্লি not মেমব্রেন, সালোকসংশ্লেষণ not ফটোসিন্থেসিস, শ্বসন not রেসপিরেশন, আদিকোষ and প্রকৃত কোষ not প্রোক্যারিওটিক and ইউক্যারিওটিক সেল, বংশবৃদ্ধি or প্রজনন not পুনরুৎপাদন). English is only for symbols, units, formulas and scientific names. Use Bangla digits. It must read as if a Bangladeshi teacher wrote it, never like a translation.
6. Names, foods, places and situations come from life in Bangladesh, and are true to it: hilsa live in rivers and the sea, not in a village pond. Leave a situation out when it adds nothing.
7. Test the subject itself. Adding up, percentages or shares of organisms, cells or people is arithmetic, not a question about a subject such as biology.`

func (b PoolBrief) versions(shape string) (string, string) {
	if b.Both {
		return "Write each question twice with exactly the same meaning and the same order: \"bn\" for the Bangla version and \"en\" for the English version.",
			`"bn": ` + shape + `, "en": ` + shape
	}
	if b.Only == "en" {
		return `Write in English only, under "en".`, `"en": ` + shape
	}

	return `Write in Bangla only, under "bn".`, `"bn": ` + shape
}

func (b PoolBrief) facts() string {
	if b.Facts == "" {
		return ""
	}

	return "\nAsk only about what this part of the chapter covers. Use it for facts and terms, not for wording:\n<<<\n" + b.Facts + "\n>>>\n"
}

func (b PoolBrief) seen() string {
	if len(b.Seen) == 0 {
		return ""
	}

	return "\nThese questions already exist. Do NOT repeat them or ask the same thing in other words:\n- " + strings.Join(b.Seen, "\n- ")
}

// poolStyles are the kinds of multiple-choice question that board papers ask.
var poolStyles = []string{
	"a direct fact or term (কোনটি..., কাকে বলে, কাজ কী)",
	"an example or non-example of an idea (কোনটি ... এর উদাহরণ)",
	"three statements i, ii, iii, asking which are correct",
	"why something happens, or what follows from it",
	"the difference between two ideas that students mix up",
	"a short real situation of 1 or 2 sentences in which the student must recognise the idea",
}

// calculates matches the subjects whose papers ask for calculations.
var calculates = regexp.MustCompile(`(?i)math|physics|chemistry|science|account|financ|statistic|quantitative|engineering|economics`)

const poolCalculation = "a calculation with a formula this subject teaches, with new numbers you choose; if this part has no formula, why something happens"

// poolExamples show the voice of a good question. They come from no book or paper.
const poolExamples = `
Good questions sound like these:
- রক্তের কোন কণিকা জীবাণু ধ্বংস করে? | লোহিত রক্তকণিকা / শ্বেত রক্তকণিকা / অণুচক্রিকা / রক্তরস
- রাতুল লক্ষ করল, টবের গাছটি জানালার আলোর দিকে বেঁকে গেছে। এর কারণ কী? | আলোর বিপরীত পাশে অক্সিন বেশি জমা হওয়া / ...
- উদ্ভিদকোষের ক্ষেত্রে— i. কোষপ্রাচীর থাকে ii. প্লাস্টিড থাকে iii. সেন্ট্রোজোম সব সময় থাকে। নিচের কোনটি সঠিক?
Do not reuse them.
`

const poolWriter = "You are an expert Bangladeshi teacher and board question setter for the NCTB curriculum. You write accurate, natural, exam-style questions."

// WritePoolMCQs writes multiple-choice questions and keeps those that are complete in every version asked for.
func (c *Client) WritePoolMCQs(ctx context.Context, b PoolBrief) ([]PoolMCQ, error) {
	var plan strings.Builder
	styles := poolStyles
	if calculates.MatchString(b.Subject) {
		styles = append(slices.Clone(styles), poolCalculation)
	}
	first := rand.IntN(len(styles))
	for i := range b.Count {
		fmt.Fprintf(&plan, "%d. %s\n", i+1, styles[(i+first)%len(styles)])
	}
	source := ""
	if b.Facts != "" {
		source = `"source": "the sentence of the text that proves the answer, copied letter for letter", `
	}
	how, shape := b.versions(`{"stem": "...", "options": ["...", "...", "...", "..."], "explanation": "..."}`)
	prompt := fmt.Sprintf(`Create exactly %d NEW multiple-choice questions for %s students, subject "%s", chapter "%s" only.
%s
Use a different idea for each question, in these styles, one per line:
%s
%s
%s8. Exactly ONE of the 4 options is correct. The other 3 are of the same kind as the answer (four organelles, four scientists, four causes), similar in length, tempting to a student who half knows the topic, and definitely wrong. Solve the question yourself before you mark the answer.
9. Never use "all of the above", "none of the above" or "both". A multi-statement question lists i, ii and iii on their own lines and ends with "নিচের কোনটি সঠিক?" / "Which is correct?", with the options "i ও ii", "i ও iii", "ii ও iii", "i, ii ও iii" ("i and ii" and so on in English).
10. explanation is 1 to 3 sentences that teach why the answer is right. It never names an option by its place or mentions a text, book or chapter.
11. difficulty is 2 for easy, 3 for board standard, 4 for hard. Mix them, mostly 3.
%s
Return JSON: {"questions": [{%s%s, "answer": 0-based index of the correct option, "difficulty": 3}]}. Options have no letter prefixes.%s
Variation code: %d.`, b.Count, b.Level, b.Subject, b.Chapter, how, plan.String(), poolRules, poolExamples, b.facts(), source, shape, b.seen(), rand.IntN(1_000_000))

	var out []PoolMCQ
	_, err := c.JSON(ctx, Request{
		Purpose: PoolWrite, BatchID: b.BatchID, System: poolWriter, Prompt: prompt,
		Temperature: 0.8, Reasoning: "medium", Timeout: 120 * time.Second, Prefer: "groq", Only: true, Careful: true, MaxTokens: 4200,
	}, func(text string) error {
		got, err := decodeList[PoolMCQ](text, "questions")
		if err != nil {
			return err
		}
		out = nil
		sources := map[string]bool{"": true}
		for _, q := range got {
			// Two questions proven by one sentence ask the same thing.
			source := Normalize(q.Source)
			if b.Facts != "" && sources[source] {
				continue
			}
			if b.usable(&q.Bn, &q.En, goodMCQ) && q.Answer >= 0 && q.Answer <= 3 && b.supports(q.Source) {
				sources[source] = true
				out = append(out, shuffled(q))
			}
		}
		if len(out) == 0 {
			return errors.New("no usable questions")
		}
		return nil
	})

	return out, err
}

// WritePoolCQs writes creative questions: a short situation and four parts worth 1, 2, 3 and 4 marks.
func (c *Client) WritePoolCQs(ctx context.Context, b PoolBrief) ([]PoolCQ, error) {
	how, shape := b.versions(`{"stem": "...", "parts": [{"prompt": "...", "model_answer": "..."}, {...}, {...}, {...}]}`)
	prompt := fmt.Sprintf(`Create exactly %d NEW creative questions (সৃজনশীল প্রশ্ন) for %s students, subject "%s", chapter "%s" only.
%s
%s
8. stem (উদ্দীপক) is a new, believable situation of 2 to 5 sentences, or a short conversation. It describes what is seen or done, and lets the student work out the idea behind it: it never names that idea, asks a question or lists what to find.
9. There are exactly 4 parts, in this order:
   ক, 1 mark, knowledge: one definition or fact, answerable without the stem. Model answer: one sentence.
   খ, 2 marks, comprehension: explain an idea of the chapter, without the stem. Model answer: 2 to 4 sentences.
   গ, 3 marks, application: cannot be answered without the stem. Model answer: a paragraph that names the idea, explains it and ties it to the stem.
   ঘ, 4 marks, higher ability: analyse, compare or judge something in the stem. Model answer: a full argument that uses the stem and ends in a clear conclusion.
10. Prompts are short and in the voice of a board paper: "... কাকে বলে?", "... ব্যাখ্যা কর।", "উদ্দীপকের ... ব্যাখ্যা কর।", "... বিশ্লেষণ কর।" or "... যুক্তিসহ মতামত দাও।" Never করুন or দিন. Each prompt asks ONE thing. All four can be answered fully from this part of the chapter, without outside knowledge.
11. Do not write the letters or the marks in the prompts.
12. difficulty is 3 for board standard or 4 for hard.
%s
Return JSON: {"questions": [{%s, "difficulty": 3}]}.%s
Variation code: %d.`, b.Count, b.Level, b.Subject, b.Chapter, how, poolRules, b.facts(), shape, b.seen(), rand.IntN(1_000_000))

	var out []PoolCQ
	_, err := c.JSON(ctx, Request{
		Purpose: PoolWrite, BatchID: b.BatchID, System: poolWriter, Prompt: prompt,
		Temperature: 0.8, Reasoning: "medium", Timeout: 120 * time.Second, Prefer: "groq", Only: true, Careful: true, MaxTokens: 4200,
	}, func(text string) error {
		got, err := decodeList[PoolCQ](text, "questions")
		if err != nil {
			return err
		}
		out = nil
		for _, q := range got {
			if b.usable(&q.Bn, &q.En, goodCQ) {
				out = append(out, q)
			}
		}
		if len(out) == 0 {
			return errors.New("no usable questions")
		}
		return nil
	})

	return out, err
}

// decodeList reads the list under a key; models sometimes send the bare list.
func decodeList[T any](text, key string) ([]T, error) {
	if strings.HasPrefix(strings.TrimSpace(text), "[") {
		text = `{"` + key + `": ` + text + `}`
	}
	var got map[string][]T
	if err := decode(text, &got); err != nil {
		return nil, err
	}

	return got[key], nil
}

// supports reports whether the sentence given as proof really stands in the chapter's text, allowing for small slips in
// copying. A question whose proof was made up is not about this chapter.
func (b PoolBrief) supports(source string) bool {
	if b.Facts == "" {
		return true
	}
	source = Normalize(marks.Replace(source))
	if len([]rune(source)) < 12 {
		return false
	}
	text := map[string]bool{}
	for _, t := range trigrams(Normalize(marks.Replace(b.Facts))) {
		text[t] = true
	}
	parts, found := trigrams(source), 0
	for _, t := range parts {
		if text[t] {
			found++
		}
	}

	return found*100 >= len(parts)*95
}

// marks takes out the signs of a formatted text, which models leave out when they copy.
var marks = strings.NewReplacer("*", "", "#", "", ">", "", "|", " ", "- ", " ")

// usable reports whether every version asked for is complete, and that Bangla is Bangla and English is English.
func (b PoolBrief) usable(bn, en *QuestionText, good func(*QuestionText) bool) bool {
	if b.Both || b.Only == "bn" {
		if !good(bn) || !banglaLetters.MatchString(bn.Stem) || borrowed.MatchString(bn.Stem+" "+strings.Join(bn.Options, " ")) {
			return false
		}
		for _, p := range bn.Parts {
			if formal.MatchString(p.Prompt) || borrowed.MatchString(p.Prompt+" "+p.ModelAnswer) {
				return false
			}
		}
	}
	if b.Both || b.Only == "en" {
		if !good(en) || banglaLetters.MatchString(en.Stem+strings.Join(en.Options, "")) {
			return false
		}
	}

	return true
}

var (
	banglaLetters = regexp.MustCompile(`\p{Bengali}`)
	// aboutText catches questions that point at a text or figure the student cannot see.
	aboutText = regexp.MustCompile(`(?i)\bthe (text|passage|textbook)\b|(in|from|according to) the (figure|chapter)|টেক্সট|পাঠ্যে|(অধ্যায়|অধ্যায়|পাঠ্যাংশ|অনুচ্ছেদ|পাঠ্যবই)(টি)?(ের| অনুযায়ী| অনুযায়ী| অনুসারে)|চিত্রে`)
	statement = regexp.MustCompile(`^[ivx]+([ ,]|$)`)
	// statementMark and asksWhich find the lines of a multi-statement question, so each stands on its own line.
	statementMark = regexp.MustCompile(`[\s,;]*\(?\b(i{1,3})[).]\s*`)
	asksWhich     = regexp.MustCompile(`\s*(নিচের কোনটি সঠিক|Which (of the following )?is correct)`)
	// borrowed catches English words in Bangla letters where the textbook has its own word.
	borrowed = regexp.MustCompile(`(^|[^\p{Bengali}])(সেল ওয়াল|সেল মেমব্রেন|অর্গানেল|ফটোসিন্থেসিস|রেসপিরেশন|মেটাবলিজম)`)
	// formal catches the polite form, which board papers never use to a student.
	formal = regexp.MustCompile(`(করুন|দিন|লিখুন|বলুন)\s*[।?]?\s*$`)
)

func goodMCQ(q *QuestionText) bool {
	d, ok := consistent(Draft{Question: q.Stem, Options: q.Options})
	if !ok || aboutText.MatchString(d.Question) || aboutText.MatchString(q.Explanation) || strings.Contains(q.Explanation, `\`) || strings.TrimSpace(q.Explanation) == "" {
		return false
	}
	if statement.MatchString(d.Options[0]) {
		d.Question = strings.TrimSpace(asksWhich.ReplaceAllString(statementMark.ReplaceAllString(d.Question, "\n$1. "), "\n$1"))
	}
	q.Stem, q.Options, q.Explanation = d.Question, d.Options, strings.TrimSpace(q.Explanation)

	return true
}

var partPrefix = regexp.MustCompile(`^\s*\(?[কখগঘa-dA-D][).:।]\s*`)

func goodCQ(q *QuestionText) bool {
	q.Stem = strings.TrimSpace(q.Stem)
	if q.Stem == "" || len(q.Parts) != 4 || strings.Contains(q.Stem, `\`) || aboutText.MatchString(q.Stem) {
		return false
	}
	for i := range q.Parts {
		p := &q.Parts[i]
		p.Prompt = strings.TrimSpace(partPrefix.ReplaceAllString(p.Prompt, ""))
		p.ModelAnswer = strings.TrimSpace(p.ModelAnswer)
		if p.Prompt == "" || p.ModelAnswer == "" || strings.Contains(p.Prompt+p.ModelAnswer, `\`) || aboutText.MatchString(p.Prompt) {
			return false
		}
	}

	return true
}

// shuffled moves the options about, the same way in both versions, because models favour some places for the answer.
// The combinations of a multi-statement question keep their usual order.
func shuffled(q PoolMCQ) PoolMCQ {
	for _, o := range append(append([]string{}, q.Bn.Options...), q.En.Options...) {
		if statement.MatchString(o) {
			return q
		}
	}
	order := rand.Perm(4)
	move := func(options []string) []string {
		if len(options) != 4 {
			return options
		}
		out := make([]string, 4)
		for to, from := range order {
			out[to] = options[from]
		}
		return out
	}
	q.Bn.Options, q.En.Options = move(q.Bn.Options), move(q.En.Options)
	for to, from := range order {
		if from == q.Answer {
			q.Answer = to
			break
		}
	}

	return q
}

const poolExaminer = "You are a strict Bangladesh education-board examiner and subject expert (NCTB curriculum). Students learn from these questions without a teacher beside them, so a wrong answer or a clumsy sentence harms them. Work carefully and turn down anything doubtful."

func (b PoolBrief) reference() string {
	if b.Facts == "" {
		return ""
	}

	return "\nThe part of the chapter they were written from, for reference:\n<<<\n" + b.Facts + "\n>>>\n"
}

// ExaminePoolMCQs has the AI solve each question without seeing the marked answer. Only questions whose answer it
// confirms, whose facts are right and whose versions agree are returned.
func (c *Client) ExaminePoolMCQs(ctx context.Context, b PoolBrief, questions []PoolMCQ) ([]PoolMCQ, error) {
	if len(questions) == 0 {
		return nil, nil
	}
	type side struct {
		Q       string   `json:"q"`
		Options []string `json:"options"`
	}
	type item struct {
		I  int   `json:"i"`
		Bn *side `json:"bn,omitempty"`
		En *side `json:"en,omitempty"`
	}
	items := make([]item, len(questions))
	for i, q := range questions {
		items[i].I = i
		if q.Bn.Stem != "" {
			items[i].Bn = &side{q.Bn.Stem, q.Bn.Options}
		}
		if q.En.Stem != "" {
			items[i].En = &side{q.En.Stem, q.En.Options}
		}
	}
	list, _ := json.Marshal(items)
	type verdict struct {
		I       int    `json:"i"`
		Correct int    `json:"correct"`
		Problem string `json:"problem"`
		OK      bool   `json:"ok"`
	}
	byIndex := map[int]verdict{}
	_, err := c.JSON(ctx, Request{
		Purpose: PoolExamine, BatchID: b.BatchID, System: poolExaminer, Prefer: "groq",
		Prompt: fmt.Sprintf(`Solve each multiple-choice question below yourself. No answer key is given.
Subject "%s", chapter "%s", %s.
%s
Return JSON {"results": [{"i": same number, "correct": 0-based index of the ONE correct option, or -1 if none is correct or more than one could be argued correct, "problem": "the worst fault in a few words, or empty", "ok": true or false}]}.
"ok" is true only if ALL of these hold, and you would put the question on a real board paper:
- every fact in it is right, and it tests this chapter, not arithmetic, general knowledge or common sense;
- a student who has not studied could not pick the answer because it is longer, more exact or the only sensible one;
- the situation, if there is one, is believable and is needed to answer;
- the Bangla is natural, in textbook terms, with no English word written in Bangla letters where Bangla has its own, and does not read like a translation;
- the bn and en versions (when both are there) ask the same thing with the options in the same order;
- no other question in this list asks the same thing; if two do, turn down the weaker one.
Expect to turn down some of them.
%s`, b.Subject, b.Chapter, b.Level, b.reference(), list),
		Temperature: 0, Reasoning: "medium", Timeout: 90 * time.Second, Only: true, Careful: true, MaxTokens: 3000,
	}, func(text string) error {
		got, err := decodeList[verdict](text, "results")
		if err != nil {
			return err
		}
		if len(got) == 0 {
			return errors.New("no verdicts")
		}
		clear(byIndex)
		for _, v := range got {
			byIndex[v.I] = v
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var kept []PoolMCQ
	for i, q := range questions {
		if v, seen := byIndex[i]; seen && v.OK && strings.TrimSpace(v.Problem) == "" && v.Correct == q.Answer {
			kept = append(kept, q)
		}
	}

	return kept, nil
}

// ExaminePoolCQs has the AI check each creative question's parts and model answers, and returns those without a fault.
func (c *Client) ExaminePoolCQs(ctx context.Context, b PoolBrief, questions []PoolCQ) ([]PoolCQ, error) {
	if len(questions) == 0 {
		return nil, nil
	}
	type part struct {
		Prompt string `json:"prompt"`
		Answer string `json:"model_answer"`
	}
	type side struct {
		Stem  string `json:"stem"`
		Parts []part `json:"parts"`
	}
	view := func(q QuestionText) *side {
		if q.Stem == "" {
			return nil
		}
		s := side{Stem: q.Stem}
		for _, p := range q.Parts {
			s.Parts = append(s.Parts, part{p.Prompt, p.ModelAnswer})
		}
		return &s
	}
	type item struct {
		I  int   `json:"i"`
		Bn *side `json:"bn,omitempty"`
		En *side `json:"en,omitempty"`
	}
	items := make([]item, len(questions))
	for i, q := range questions {
		items[i] = item{i, view(q.Bn), view(q.En)}
	}
	list, _ := json.Marshal(items)
	type verdict struct {
		I       int    `json:"i"`
		OK      bool   `json:"ok"`
		Problem string `json:"problem"`
	}
	good := map[int]bool{}
	_, err := c.JSON(ctx, Request{
		Purpose: PoolExamine, BatchID: b.BatchID, System: poolExaminer, Prefer: "groq",
		Prompt: fmt.Sprintf(`Check each creative question (সৃজনশীল প্রশ্ন) below. Its four parts carry 1, 2, 3 and 4 marks.
Subject "%s", chapter "%s", %s.
%s
Answer each part yourself first, then compare with its model answer.
Return JSON {"results": [{"i": same number, "problem": "the worst fault, or empty", "ok": true or false}]}.
"ok" is true only if ALL of these hold, and you would put the question on a real board paper: every fact in the stem and the model answers is right, and the situation could really happen in Bangladesh; each prompt asks one thing; the whole question can be answered from this chapter; each model answer would get full marks; parts 3 and 4 need the stem; the stem does not give their answers away; it belongs to this subject and chapter; the Bangla is natural, in textbook terms and in the voice of a board paper; and the bn and en versions (when both are there) say the same thing.
%s`, b.Subject, b.Chapter, b.Level, b.reference(), list),
		Temperature: 0, Reasoning: "medium", Timeout: 90 * time.Second, Only: true, Careful: true, MaxTokens: 3000,
	}, func(text string) error {
		got, err := decodeList[verdict](text, "results")
		if err != nil {
			return err
		}
		if len(got) == 0 {
			return errors.New("no verdicts")
		}
		clear(good)
		for _, v := range got {
			good[v.I] = v.OK && strings.TrimSpace(v.Problem) == ""
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var kept []PoolCQ
	for i, q := range questions {
		if good[i] {
			kept = append(kept, q)
		}
	}

	return kept, nil
}

// About puts the questions that share the most words with a text first, so a writer is told of the ones it is most likely
// to repeat.
func About(text string, questions []string) []string {
	words := map[string]bool{}
	for _, w := range strings.Fields(Normalize(marks.Replace(text))) {
		words[w] = true
	}
	share := make(map[string]float64, len(questions))
	for _, q := range questions {
		all, n := strings.Fields(Normalize(q)), 0
		for _, w := range all {
			if words[w] {
				n++
			}
		}
		share[q] = float64(n) / float64(max(1, len(all)))
	}
	out := slices.Clone(questions)
	slices.SortStableFunc(out, func(a, b string) int { return cmp.Compare(share[b], share[a]) })

	return out
}
