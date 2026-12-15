package models

import "time"

type ReportStatus string

const (
	ReportOpen      ReportStatus = "open"
	ReportFixed     ReportStatus = "fixed"
	ReportDismissed ReportStatus = "dismissed"
)

var ReportReasons = []string{"wrong_answer", "no_correct_option", "unclear", "typo", "out_of_syllabus", "other"}

type Report struct {
	ID         int64        `json:"id"`
	QuestionID int64        `json:"question_id"`
	UserID     *int64       `json:"user_id"`
	Reason     string       `json:"reason"`
	Note       *string      `json:"note"`
	Status     ReportStatus `json:"status" db:",default"`
	ResolvedBy *int64       `json:"resolved_by"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}

type AIRequest struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	Purpose   string    `json:"purpose"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model"`
	OK        bool      `json:"ok" db:"ok"`
	Millis    int       `json:"millis"`
	Tokens    int       `json:"tokens" db:",default"`
	Error     *string   `json:"error"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (AIRequest) TableName() string {
	return "ai_requests"
}
