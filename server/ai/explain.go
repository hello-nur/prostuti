package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	return c.explainMCQs(ctx, "groq", subject, level, chapter, questions)
}

// SecondOpinion solves questions like ExplainMCQs, by Gemini where the site has its key, because another AI seldom makes the
// same mistake as the one that solved them first.
func (c *Client) SecondOpinion(ctx context.Context, subject, level, chapter string, questions []QuestionText) (map[int]Solution, error) {
	return c.explainMCQs(ctx, "gemini", subject, level, chapter, questions)
}

func (c *Client) explainMCQs(ctx context.Context, provider, subject, level, chapter string, questions []QuestionText) (map[int]Solution, error) {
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
		Purpose: PackExplain, System: poolExaminer, Prefer: provider,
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
