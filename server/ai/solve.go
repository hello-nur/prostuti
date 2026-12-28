package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Unsolved is the answer to a question that has no right option, or more than one.
const Unsolved = -1

// SolveMCQs has the AI answer multiple-choice questions of one chapter that someone else wrote. It is not shown their
// answers, so the caller can compare. A question it left out is missing from the result.
func (c *Client) SolveMCQs(ctx context.Context, subject, level, chapter string, questions []QuestionText) (map[int]int, error) {
	return c.solveMCQs(ctx, Request{Prefer: "groq"}, subject, level, chapter, questions)
}

func (c *Client) solveMCQs(ctx context.Context, by Request, subject, level, chapter string, questions []QuestionText) (map[int]int, error) {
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
		I       *int `json:"i"`
		Correct *int `json:"correct"`
	}
	solved := map[int]int{}
	_, err = c.JSON(ctx, Request{
		Purpose: PackCheck, Part: by.Part, by: by.by, System: poolExaminer, Prefer: by.Prefer,
		Prompt: fmt.Sprintf(`Solve each multiple-choice question below yourself. No answer key is given.
Subject "%s", chapter "%s", %s.
Answer as the NCTB textbook of Bangladesh does. Work out every calculation.
Return JSON {"results": [{"i": same number, "correct": 0-based index of the ONE correct option, or -1 if none is correct, more than one is correct, or something needed to answer is missing}]}, one entry for every question.
%s`, subject, chapter, level, list),
		Temperature: 0, Reasoning: "medium", Timeout: 90 * time.Second, Only: true, Careful: true, MaxTokens: 4000,
	}, func(text string) error {
		got, err := decodeList[verdict](text, "results")
		if err != nil {
			return err
		}
		clear(solved)
		for _, v := range got {
			if v.I != nil && v.Correct != nil && *v.I >= 0 && *v.I < len(questions) {
				solved[*v.I] = *v.Correct
			}
		}
		if len(solved) == 0 {
			return errors.New("no answers")
		}
		return nil
	})

	return solved, err
}
