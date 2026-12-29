package models

import "time"

// PublishStatus is how far a publish of many questions is.
type PublishStatus string

const (
	PublishRunning PublishStatus = "running"
	PublishDone    PublishStatus = "done"
	PublishUndoing PublishStatus = "undoing"
	PublishUndone  PublishStatus = "undone"
)

// Active reports whether the worker still has questions to go through.
func (s PublishStatus) Active() bool { return s == PublishRunning || s == PublishUndoing }

// QuestionPublish is one time that staff published every question of a filter at once.
type QuestionPublish struct {
	ID         int64          `json:"id"`
	UserID     *int64         `json:"user_id"`
	FromStatus QuestionStatus `json:"from_status"`
	Status     PublishStatus  `json:"status"`
	Total      int            `json:"total"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}
