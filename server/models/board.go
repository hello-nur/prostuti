package models

import "time"

// Board question statuses: a moderator lets each question through before teachers and other students see it.
const (
	BoardPending  = "pending"
	BoardApproved = "approved"
	BoardRejected = "rejected"
)

// BoardQuestion is a student's question on the Ask a teacher board of a subject.
type BoardQuestion struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	SubjectID   int64      `json:"subject_id"`
	ChapterID   *int64     `json:"chapter_id"`
	Body        string     `json:"body"`
	Status      string     `json:"status" db:",default"`
	ModeratedBy *int64     `json:"-"`
	ModeratedAt *time.Time `json:"moderated_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// BoardAnswer is an approved teacher's answer to a board question.
type BoardAnswer struct {
	ID              int64     `json:"id"`
	BoardQuestionID int64     `json:"board_question_id"`
	TeacherID       int64     `json:"teacher_id"`
	Body            string    `json:"body"`
	Hidden          bool      `json:"hidden" db:",default"`
	CardTopicID     *int64    `json:"card_topic_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
