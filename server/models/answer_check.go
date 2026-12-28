package models

import "time"

// CheckResult is what became of a question whose answer the AI checked.
type CheckResult string

const (
	CheckWaiting CheckResult = "waiting"
	// CheckAgreed means the AI came to the answer the question has.
	CheckAgreed CheckResult = "agreed"
	CheckFixed  CheckResult = "fixed"
	// CheckUnsure means the AI could not settle it, so a reviewer must.
	CheckUnsure CheckResult = "unsure"
	// CheckUndone is a fix that staff took back.
	CheckUndone CheckResult = "undone"
)

// AnswerCheck is a question staff had the AI check for a wrong answer. A fixed one remembers what it replaced.
type AnswerCheck struct {
	ID             int64       `json:"id"`
	QuestionID     int64       `json:"question_id"`
	UserID         *int64      `json:"user_id"`
	Result         CheckResult `json:"result" db:",default"`
	Tries          int         `json:"tries" db:",default"`
	OldOptionID    *int64      `json:"old_option_id"`
	NewOptionID    *int64      `json:"new_option_id"`
	OldExplanation *string     `json:"old_explanation"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
}
