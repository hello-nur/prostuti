package ai

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// IELTSScore is the AI's view of an IELTS Writing answer: a band for each public criterion and feedback in both
// languages.
type IELTSScore struct {
	Task       float64 `json:"task"`
	Coherence  float64 `json:"coherence"`
	Lexical    float64 `json:"lexical"`
	Grammar    float64 `json:"grammar"`
	FeedbackEn string  `json:"feedback_en"`
	FeedbackBn string  `json:"feedback_bn"`
}

// ScoreIELTS scores an IELTS Writing Task 1 or Task 2 answer against the four public band descriptors.
func (c *Client) ScoreIELTS(ctx context.Context, task int, prompt, essay string, words int, userID *int64) (IELTSScore, error) {
	first := "Task Achievement"
	if task == 2 {
		first = "Task Response"
	}
	var out IELTSScore
	_, err := c.JSON(ctx, Request{
		Purpose: "ielts-writing",
		UserID:  userID,
		System: fmt.Sprintf(`You are an experienced IELTS Writing examiner. Score the answer against the four public band descriptors:
%s, Coherence and Cohesion, Lexical Resource, and Grammatical Range and Accuracy. Give each a whole band from 0 to 9.
Task %d needs at least %d words; an answer that is too short cannot score well on %s.
Be honest but encouraging: say what was done well, then the two or three changes that would raise the band most.`,
			first, task, map[int]int{1: 150, 2: 250}[task], first),
		Prompt: fmt.Sprintf(`The task:
%s

The student's answer (%d words):
%s

Return JSON {"task":0,"coherence":0,"lexical":0,"grammar":0,"feedback_en":"feedback in English, under 150 words","feedback_bn":"the same feedback in Bangla"}.`, prompt, words, essay),
		Temperature: 0.1,
		Reasoning:   "medium",
		Timeout:     90 * time.Second,
	}, func(text string) error {
		var got IELTSScore
		if err := decode(text, &got); err != nil {
			return err
		}
		for _, b := range []float64{got.Task, got.Coherence, got.Lexical, got.Grammar} {
			if b < 0 || b > 9 {
				return fmt.Errorf("band %v is outside 0 to 9", b)
			}
		}
		if strings.TrimSpace(got.FeedbackEn) == "" {
			return fmt.Errorf("no feedback")
		}
		out = got

		return nil
	})

	return out, err
}
