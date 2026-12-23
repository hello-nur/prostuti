package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	Photo int `json:"photo,omitempty"`
}

// CQMark is the AI's verdict on one part.
type CQMark struct {
	Number   int    `json:"part"`
	Read     string `json:"read"`
	Marks    int    `json:"marks"`
	Missing  string `json:"missing"`
	Feedback string `json:"feedback"`
}

// photosPerCall is the most photos one call reads: Groq's photo model takes three, and two leave room for the rest of
// the question under its free limit a minute.
const photosPerCall = 2

// MarkCQ marks a student's answers to a creative question against the model answers and the rubric. Marks are
// returned as the AI gave them; the caller keeps each within its part's marks. Answers with many photos are marked in turns.
func (c *Client) MarkCQ(ctx context.Context, stem, language, rubric string, parts []CQPart, images []Image, userID *int64) ([]CQMark, error) {
	if len(images) <= photosPerCall {
		return c.markCQ(ctx, stem, language, rubric, parts, images, userID)
	}

	var out []CQMark
	var some []CQPart
	var photos []Image
	mark := func() error {
		if len(some) == 0 {
			return nil
		}
		marks, err := c.markCQ(ctx, stem, language, rubric, some, photos, userID)
		out, some, photos = append(out, marks...), nil, nil
		return err
	}
	for _, p := range parts {
		if p.Photo > 0 {
			if len(photos) == photosPerCall {
				if err := mark(); err != nil {
					return nil, err
				}
			}
			photos = append(photos, images[p.Photo-1])
			p.Photo = len(photos)
		}
		some = append(some, p)
	}

	if err := mark(); err != nil {
		return nil, err
	}

	return out, nil
}

func (c *Client) markCQ(ctx context.Context, stem, language, rubric string, parts []CQPart, images []Image, userID *int64) ([]CQMark, error) {
	in, _ := json.Marshal(parts)
	lang := "Bangla"
	if language == "en" {
		lang = "English"
	}
	prompt := fmt.Sprintf(`The creative question's stem (উদ্দীপক):
%s

The parts, each with its marks, the model answer and the student's answer. A part with "photo": N was handwritten:
read it from photo N. A part with neither a typed answer nor a photo was left blank and gets 0.
%s

Return JSON {"parts":[{"part":1,"read":"the student's answer as you read it","marks":0,"missing":"what the answer lacked for full marks, or empty","feedback":"one or two kind, specific sentences on how to do better"}]}, one entry for each part listed.
Write "missing" and "feedback" in %s.`, stem, in, lang)

	var out []CQMark
	_, err := c.JSON(ctx, Request{
		Purpose: "cq-marking",
		UserID:  userID,
		System: `You are an experienced Bangladesh secondary board examiner marking a student's creative question (সৃজনশীল প্রশ্ন) answer.
Follow the rubric exactly. Be fair and encouraging, never harsh. If a photo is unreadable, say so in "read" and give 0 for that part.
Rubric:
` + rubric,
		Prompt:      prompt,
		Temperature: 0.1,
		Reasoning:   "medium",
		Timeout:     90 * time.Second,
		Images:      images,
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
