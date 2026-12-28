package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Solution is the AI's own answer to a question, with its reason.
type Solution struct {
	// Correct is the option's index, or Unsolved.
	Correct int
	Reason  string
}

// ExplainMCQs has the AI answer multiple-choice questions of one chapter and give its reason for each. It is not shown
// their answers, so a reason never defends a wrong key. A question it left out is missing from the result.
func (c *Client) ExplainMCQs(ctx context.Context, subject, level, chapter string, questions []QuestionText) (map[int]Solution, error) {
	return c.explainMCQs(ctx, Request{Prefer: "groq"}, subject, level, chapter, questions)
}

// FirstAnswer solves questions like SolveMCQs and says which AI did. It asks Groq, and Gemini when Groq cannot answer; with
// spareGroq the other way round, to leave what Groq has left to students. An admin's choice for this part goes before both.
func (c *Client) FirstAnswer(ctx context.Context, spareGroq bool, subject, level, chapter string, questions []QuestionText) (map[int]int, string, error) {
	if _, chosen := c.route(PartFixFirst, false); chosen {
		by := ""
		solved, err := c.solveMCQs(ctx, Request{Part: PartFixFirst, by: &by}, subject, level, chapter, questions)
		return solved, by, err
	}
	provider := "groq"
	if spareGroq {
		provider = "gemini"
	}

	return either(ctx, c, provider, func(provider string) (map[int]int, error) {
		return c.solveMCQs(ctx, Request{Part: PartFixFirst, Prefer: provider}, subject, level, chapter, questions)
	})
}

// SecondOpinion solves questions like ExplainMCQs, by another AI than the one that solved them first, because one that is asked
// twice repeats its own mistakes. While the other AI cannot answer it fails, for the caller to try later. Only where the
// site has no other AI for this part does the first one answer again, and other is false.
func (c *Client) SecondOpinion(ctx context.Context, first, subject, level, chapter string, questions []QuestionText) (solved map[int]Solution, other bool, err error) {
	calls, chosen := c.route(PartFixSecond, false)
	if !chosen {
		calls = slices.DeleteFunc(calls, func(one call) bool { return one.provider != "groq" && one.provider != "gemini" })
	}
	req := Request{Part: PartFixSecond}
	for _, one := range calls {
		if first != "" && one.provider != first {
			req.not, other = first, true
			if !chosen {
				req.Prefer = one.provider
			}
			break
		}
	}
	if !other && !chosen {
		req.Prefer = first
	}
	solved, err = c.explainMCQs(ctx, req, subject, level, chapter, questions)

	return solved, other, err
}

// either asks one of Groq and Gemini, and the other when that one has no key or fails. It returns which one answered.
func either[T any](ctx context.Context, c *Client, provider string, ask func(provider string) (T, error)) (T, string, error) {
	keys := map[string]string{"groq": c.GroqKey, "gemini": c.GeminiKey}
	other := map[string]string{"groq": "gemini", "gemini": "groq"}[provider]
	if keys[provider] == "" {
		provider, other = other, provider
	}
	answer, err := ask(provider)
	if err == nil || keys[other] == "" || ctx.Err() != nil || errors.Is(err, ErrBudget) {
		return answer, provider, err
	}
	answer, again := ask(other)
	if again != nil {
		return answer, "", errors.Join(err, again)
	}

	return answer, other, nil
}

func (c *Client) explainMCQs(ctx context.Context, by Request, subject, level, chapter string, questions []QuestionText) (map[int]Solution, error) {
	type item struct {
		I       int      `json:"i"`
		Q       string   `json:"q"`
		Options []string `json:"options"`
	}
	items := make([]item, len(questions))
	for i, q := range questions {
		items[i] = item{i, q.Stem, q.Options}
	}
	list, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	type verdict struct {
		I       *int   `json:"i"`
		Correct *int   `json:"correct"`
		Reason  string `json:"reason"`
	}
	solved := map[int]Solution{}
	_, err = c.JSON(ctx, Request{
		Purpose: PackExplain, Part: by.Part, by: by.by, not: by.not, System: poolExaminer, Prefer: by.Prefer,
		Prompt: fmt.Sprintf(`Solve each multiple-choice question below yourself. No answer key is given.
Subject "%s", chapter "%s", %s.
Answer as the NCTB textbook of Bangladesh does. Work out every calculation.
Then give the reason in one or two short sentences a student understands, in the language of the question. State the fact or the working; do not name option letters, and do not add facts you are unsure of. Put formulas between $ signs.
Return JSON {"results": [{"i": same number, "correct": 0-based index of the ONE correct option, or -1 if none is correct, more than one is correct, or something needed to answer is missing, "reason": "..."}]}, one entry for every question.
%s`, subject, chapter, level, list),
		Temperature: 0, Reasoning: "medium", Timeout: 90 * time.Second, Only: true, Careful: true, MaxTokens: 5000,
	}, func(text string) error {
		got, err := decodeList[verdict](text, "results")
		if err != nil {
			return err
		}
		clear(solved)
		for _, v := range got {
			if v.I != nil && v.Correct != nil && *v.I >= 0 && *v.I < len(questions) {
				solved[*v.I] = Solution{*v.Correct, strings.TrimSpace(v.Reason)}
			}
		}
		if len(solved) == 0 {
			return errors.New("no answers")
		}
		return nil
	})

	return solved, err
}
