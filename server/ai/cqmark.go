package ai

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// CQPart is one part of a creative question with the student's answer, for marking.
type CQPart struct {
	Number      int    `json:"part"`
	Label       string `json:"label"`
	Prompt      string `json:"question"`
	Marks       int    `json:"marks"`
	ModelAnswer string `json:"model_answer"`
	Answer      string `json:"typed_answer,omitempty"`
	// Photo is the 1-based number of the photo holding this part's handwritten answer, or 0.
	Photo int `json:"-"`
	// Handwritten is what that photo says.
	Handwritten string `json:"handwritten_answer,omitempty"`
}

// CQMark is the AI's verdict on one part.
type CQMark struct {
	Number   int    `json:"part"`
	Read     string `json:"read"`
	Marks    int    `json:"marks"`
	Missing  string `json:"missing"`
	Feedback string `json:"feedback"`
}

// MarkCQ marks a student's answers to a creative question against the model answers and the rubric. Marks are
// returned as the AI gave them; the caller keeps each within its part's marks. Handwritten answers are read first.
func (c *Client) MarkCQ(ctx context.Context, stem, language, rubric string, parts []CQPart, images []Image, userID *int64) ([]CQMark, error) {
	parts = slices.Clone(parts)
	for i, p := range parts {
		if p.Photo == 0 {
			continue
		}
		text, err := c.ReadPhoto(ctx, "cq-reading", "a student's handwritten answer to an exam question", images[p.Photo-1], userID)
		if err != nil {
			return nil, err
		}
		parts[i].Handwritten = cmp.Or(text, "(the photo is unreadable)")
	}

	in, _ := json.Marshal(parts)
	lang := "Bangla"
	if language == "en" {
		lang = "English"
	}
	prompt := fmt.Sprintf(`The creative question's stem (উদ্দীপক):
%s

The parts, each with its marks, the model answer and the student's answer. A "handwritten_answer" was
read from a photo by a computer, so do not take marks off for what looks like a misread letter. A part with neither a typed nor a handwritten answer was left blank and gets 0.
%s

Return JSON {"parts":[{"part":1,"read":"the student's answer as you read it","marks":0,"missing":"what the answer lacked for full marks, or empty","feedback":"one or two kind, specific sentences on how to do better"}]}, one entry for each part listed.
Write "missing" and "feedback" in %s.`, stem, in, lang)

	var out []CQMark
	_, err := c.JSON(ctx, Request{
		Purpose: "cq-marking",
		UserID:  userID,
		System: `You are an experienced Bangladesh secondary board examiner marking a student's creative question (সৃজনশীল প্রশ্ন) answer.
Follow the rubric exactly. Be fair and encouraging, never harsh. If a handwritten answer is unreadable, say so in "read" and give 0 for that part.
Rubric:
` + rubric,
		Prompt:      prompt,
		Temperature: 0.1,
		Reasoning:   "medium",
		Timeout:     90 * time.Second,
		MaxTokens:   3500,
	}, func(text string) error {
		var got struct {
			Parts []CQMark `json:"parts"`
		}
		if err := decode(text, &got); err != nil {
			return err
		}
		seen := map[int]bool{}
		for _, m := range got.Parts {
			seen[m.Number] = true
		}
		for _, p := range parts {
			if !seen[p.Number] {
				return fmt.Errorf("no mark for part %d", p.Number)
			}
		}
		for _, m := range got.Parts {
			if strings.TrimSpace(m.Feedback) == "" && m.Marks < 0 {
				return errors.New("a part has a negative mark and no feedback")
			}
		}
		out = got.Parts

		return nil
	})

	return out, err
}
