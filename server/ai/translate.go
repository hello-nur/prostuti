package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// QuestionText is the words of one question, without its answer key.
type QuestionText struct {
	Stem        string     `json:"stem"`
	Options     []string   `json:"options"`
	Pairs       []string   `json:"pairs"`
	Parts       []PartText `json:"parts"`
	Explanation string     `json:"explanation"`
}

type PartText struct {
	Prompt      string `json:"prompt"`
	ModelAnswer string `json:"model_answer"`
}

// Translate writes a question in the other version of the curriculum, in the words its textbook uses. Options, pairs
// and parts keep their order.
func (c *Client) Translate(ctx context.Context, subject string, q QuestionText, to string, userID *int64) (QuestionText, error) {
	language := "English, as in the English-version NCTB textbooks and board question papers"
	if to == "bn" {
		language = `Bangla, as in the Bangla-version NCTB textbooks and board question papers: the textbook's own Bangla terms (কোষ, not সেল; বেগ, not ভেলোসিটি), short board-style sentences, and English only for symbols, units and formulas`
	}
	in, _ := json.Marshal(q)

	var out QuestionText
	_, err := c.JSON(ctx, Request{
		Purpose: "translate",
		UserID:  userID,
		System:  "You are an expert Bangladeshi teacher who writes the same exam question for the Bangla version and the English version of the NCTB curriculum.",
		Prompt: fmt.Sprintf(`Write this %s question in %s.
Keep the meaning, the numbers, the formulas and the LaTeX between dollar signs exactly. Keep every list in the same order and of the same length. Leave an empty text empty.
%s
Return only JSON with the same keys: {"stem":"","options":[],"pairs":[],"parts":[{"prompt":"","model_answer":""}],"explanation":""}.`, subject, language, in),
		Temperature: 0.2,
		Reasoning:   "medium",
		Timeout:     60 * time.Second,
	}, func(text string) error {
		var got QuestionText
		if err := decode(text, &got); err != nil {
			return err
		}
		if strings.TrimSpace(got.Stem) == "" {
			return errors.New("no question text")
		}
		if len(got.Options) != len(q.Options) || len(got.Pairs) != len(q.Pairs) || len(got.Parts) != len(q.Parts) {
			return errors.New("a list has a different length")
		}
		out = got

		return nil
	})

	return out, err
}
