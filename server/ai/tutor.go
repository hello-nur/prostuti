package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Turn is one message of a tutor chat: role is "user" or "assistant".
type Turn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

const (
	// tutorMemory is about how many tokens of the chat go with a question, and tutorReply the longest answer. With the
	// instructions they stay under the 8,000 tokens a minute of Groq's free plan, which refuses anything larger outright.
	tutorMemory = 4000
	tutorReply  = 3200
	// glimpse is how much of an old message is kept once the chat no longer fits whole.
	glimpse = 240
)

// Tutor answers the student's last message, with the earlier turns as context. about is the chat's subject or topic,
// such as "Physics — Vectors", or "" for a general chat. onText, when set, gets the answer piece by piece as it is
// written; an empty piece means it starts again.
func (c *Client) Tutor(ctx context.Context, level, about string, history []Turn, userID *int64, onText func(string)) (string, error) {
	if len(history) == 0 {
		return "", errors.New("nothing to answer")
	}

	focus := ""
	if about != "" {
		focus = "\nThis chat is about " + about + ": keep answers on it unless the student changes the topic."
	}
	history = remember(history, tutorMemory)
	question := history[len(history)-1].Content

	text, err := c.JSON(ctx, Request{
		Purpose: "tutor",
		UserID:  userID,
		System: fmt.Sprintf(`You are Prostuti's friendly tutor for a Bangladeshi %s student, following the NCTB curriculum.

The conversation:
- Every message continues the same chat. "these", "them", "number 7", "the last one", "এগুলো", "এই প্রশ্নগুলো" or "answers" mean what is already written above. Find it and work on exactly that.
- When the student asks for the answers to questions listed above, answer those same questions: all of them, in the same order, with the same numbers. Never swap in new questions. Repeat each question in a few words, then its answer.
- When the student asks for a number of things, such as 25 questions, give exactly that many, numbered from 1.
- For a list of more than 8 answers, keep each to one or two lines so the whole list fits.

Answer in the language the student wrote in (Bangla or English; answer Banglish in Bangla). Explain step by step in short paragraphs, like a good teacher, and check facts against the NCTB textbooks. Work out every calculation before you state it. If you are not sure of a fact, say so.
Questions you wrote in this chat, homework and past papers are practice: give full answers. Only when the student says they are sitting an exam right now, teach the method instead.
Stay on study topics; politely decline anything else.
Use simple Markdown: **bold**, lists and short headings, no tables. Write math with Unicode (×, ÷, √, ², π, θ), not LaTeX.%s`, level, focus),
		History:     history[:len(history)-1],
		Prompt:      question,
		Text:        true,
		OnText:      onText,
		Temperature: 0.3,
		Reasoning:   "low",
		Timeout:     45 * time.Second,
		MaxTokens:   tutorReply,
	}, func(text string) error {
		if strings.TrimSpace(unwrapReply(text)) == "" {
			return errors.New("empty reply")
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(unwrapReply(text)), nil
}

// unwrapReply takes the answer out of the JSON some models put it in even when asked for plain text.
func unwrapReply(text string) string {
	var out struct {
		Reply string `json:"reply"`
	}
	if strings.HasPrefix(strings.TrimSpace(text), "{") && decode(text, &out) == nil && out.Reply != "" {
		return out.Reply
	}

	return text
}

// remember fits a chat into about budget tokens. The newest messages stay whole, because students refer back to them;
// older ones shrink to their opening, and the oldest go once even that does not fit. The last message always stays.
func remember(history []Turn, budget int) []Turn {
	kept := make([]Turn, 0, len(history))
	for i := len(history) - 1; i >= 0; i-- {
		turn := history[i]
		newest := len(kept) < 3
		cost := tokens(turn.Content)
		if cost > budget {
			letters := glimpse
			if newest {
				letters = max(glimpse, len([]rune(turn.Content))*max(budget, 0)/cost)
			}
			if r := []rune(turn.Content); len(r) > letters {
				turn.Content = string(r[:letters]) + "…"
			}
			cost = tokens(turn.Content)
		}
		if cost > budget && len(kept) > 0 {
			break
		}
		budget -= cost
		kept = append(kept, turn)
	}
	for i, j := 0, len(kept)-1; i < j; i, j = i+1, j-1 {
		kept[i], kept[j] = kept[j], kept[i]
	}

	return kept
}

// tokens estimates a text's length for the AI: about four English letters to a token, but fewer than two Bangla ones.
func tokens(text string) int {
	ascii, other := 0, 0
	for _, r := range text {
		if r < 128 {
			ascii++
		} else {
			other++
		}
	}

	return ascii/4 + other*6/10 + 4
}
