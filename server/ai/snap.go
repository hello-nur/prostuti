package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SnapChapter is one chapter the student studies, so the AI can say which the photographed question belongs to.
type SnapChapter struct {
	ID   int64
	Name string
}

// SnapSimilar is a practice question the AI wrote like the photographed one.
type SnapSimilar struct {
	Q           string   `json:"q"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	Explanation string   `json:"explanation"`
}

// SnapResult is the AI's reading and step-by-step explanation of a photographed question.
type SnapResult struct {
	Read      string        `json:"read"`
	ChapterID int64         `json:"chapter_id"`
	Steps     string        `json:"steps"`
	Answer    string        `json:"answer"`
	Similar   []SnapSimilar `json:"similar"`
}

// ExplainSnap reads a photographed question, explains it step by step in the student's language, names its chapter
// from the list when it fits one, and writes three similar multiple-choice questions.
func (c *Client) ExplainSnap(ctx context.Context, level, language string, chapters []SnapChapter, photo Image, userID *int64) (SnapResult, error) {
	question, err := c.ReadPhoto(ctx, "snap-reading", "a question from a book or an exam paper", photo, userID)
	if err != nil || question == "" {
		return SnapResult{}, err
	}

	lang := "Bangla"
	if language == "en" {
		lang = "English"
	}
	var list strings.Builder
	for _, ch := range chapters {
		fmt.Fprintf(&list, "%d: %s\n", ch.ID, ch.Name)
	}
	prompt := fmt.Sprintf(`This was read from a photo of a %s student's book or exam paper:
<<<
%s
>>>
1. Write the question out cleanly, mending only obvious reading slips ("read").
2. Explain how to solve it step by step, like a patient teacher, in %s ("steps", short numbered steps; math in Unicode like ×, ÷, √, ², not LaTeX).
3. Give the final answer in a line ("answer").
4. If the question belongs to one of these chapters, give its number as "chapter_id", else 0:
%s
5. Write 3 similar multiple-choice questions in %s on the same idea, each with 4 options, the index of the right one (0-3) and a one-line explanation.
Return JSON {"read":"","steps":"","answer":"","chapter_id":0,"similar":[{"q":"","options":["","","",""],"answer":0,"explanation":""}]}.
If it holds no study question, return {"read":"","steps":"","answer":"","chapter_id":0,"similar":[]}.`, level, question, lang, list.String(), lang)

	var out SnapResult
	_, err = c.JSON(ctx, Request{
		Purpose: "snap",
		UserID:  userID,
		System: `You are Prostuti's tutor for Bangladeshi students, following the NCTB curriculum. Explain clearly and check your working.
Only help with study questions; if the text is anything else, return the empty JSON.`,
		Prompt:      prompt,
		Temperature: 0.3,
		Reasoning:   "medium",
		Timeout:     90 * time.Second,
		MaxTokens:   3000,
	}, func(text string) error {
		var got SnapResult
		if err := decode(text, &got); err != nil {
			return err
		}
		var keep []SnapSimilar
		for _, s := range got.Similar {
			if strings.TrimSpace(s.Q) != "" && len(s.Options) == 4 && s.Answer >= 0 && s.Answer < 4 {
				keep = append(keep, s)
			}
		}
		got.Similar = keep
		if strings.TrimSpace(got.Read) != "" && strings.TrimSpace(got.Steps) == "" {
			return errors.New("no explanation")
		}
		out = got

		return nil
	})

	return out, err
}
