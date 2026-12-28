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
	ID        int64  `json:"id"`
	UserID    *int64 `json:"user_id"`
	AIBatchID *int64 `json:"ai_batch_id" db:"ai_batch_id"`
	Purpose   string `json:"purpose"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	OK        bool   `json:"ok" db:"ok"`
	Millis    int    `json:"millis"`
	Tokens    int    `json:"tokens" db:",default"`
	// Micros is the price in millionths of a US dollar, for the services that are paid by the request.
	Micros    int64     `json:"micros" db:",default"`
	Error     *string   `json:"error"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (AIRequest) TableName() string {
	return "ai_requests"
}

type AIBatchStatus string

const (
	BatchQueued  AIBatchStatus = "queued"
	BatchRunning AIBatchStatus = "running"
	BatchDone    AIBatchStatus = "done"
	BatchFailed  AIBatchStatus = "failed"
)

// AIBatch is one "write questions" request from a reviewer: a queued job that makes several AI calls and saves questions for review.
type AIBatch struct {
	ID         int64        `json:"id"`
	UserID     *int64       `json:"user_id"`
	ChapterID  int64        `json:"chapter_id"`
	Type       QuestionType `json:"type" db:",default"`
	Count      int          `json:"count"`
	Difficulty int          `json:"difficulty"`
	Language   string       `json:"language"`
	Focus      string       `json:"focus" db:",default"`
	// YearFrom and YearTo are the exam years to follow, or nil for any year.
	YearFrom   *int          `json:"year_from"`
	YearTo     *int          `json:"year_to"`
	Status     AIBatchStatus `json:"status" db:",default"`
	Saved      int           `json:"saved" db:",default"`
	Error      *string       `json:"error"`
	StartedAt  *time.Time    `json:"started_at"`
	FinishedAt *time.Time    `json:"finished_at"`
	SeenAt     *time.Time    `json:"seen_at"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`

	Chapter  *Chapter    `json:"chapter,omitzero" model:"belongs_to"`
	Requests []AIRequest `json:"requests,omitzero" model:"has_many,foreign_key=ai_batch_id"`
}

func (AIBatch) TableName() string {
	return "ai_batches"
}

func (b *AIBatch) Finished() bool {
	return b.Status == BatchDone || b.Status == BatchFailed
}
