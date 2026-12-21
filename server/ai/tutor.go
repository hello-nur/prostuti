package ai

import (
	"context"
	"encoding/json"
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

// Tutor answers the student's last message, with the earlier turns as context. about is the chat's subject or topic,
// such as "Physics — Vectors", or "" for a general chat.
func (c *Client) Tutor(ctx context.Context, level, about string, history []Turn, userID *int64) (string, error) {
	if len(history) == 0 {
		return "", errors.New("nothing to answer")
	}

	focus := ""
	if about != "" {
		focus = "\nThis chat is about " + about + ": keep answers on it unless the student changes the topic."
	}

	transcript, _ := json.Marshal(history)
	prompt := fmt.Sprintf(`The chat so far, oldest first, as JSON. Reply to the last "user" message.
%s
Return JSON {"reply": "..."}.`, transcript)

	var reply string
	_, err := c.JSON(ctx, Request{
		Purpose: "tutor",
		UserID:  userID,
		System: fmt.Sprintf(`You are Prostuti's friendly tutor for a Bangladeshi %s student, following the NCTB curriculum.
Answer in the language the student wrote in (Bangla or English). Explain step by step in short paragraphs, like a good teacher, and check facts against the NCTB textbooks.
If the student asks you to just give answers to an ongoing exam, teach the method instead. Stay on study topics; politely decline anything else.
Write math with Unicode (×, ÷, √, ², π, θ), not LaTeX.%s`, level, focus),
		Prompt:      prompt,
		Temperature: 0.4,
		Reasoning:   "low",
		Timeout:     45 * time.Second,
	}, func(text string) error {
		var out struct {
			Reply string `json:"reply"`
		}
		if err := decode(text, &out); err != nil {
			return err
		}
		if strings.TrimSpace(out.Reply) == "" {
			return errors.New("empty reply")
		}
		reply = strings.TrimSpace(out.Reply)
		return nil
	})

	return reply, err
}
