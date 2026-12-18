package models

import "time"

// CQAnswer is a student's written answer to a creative question, marked part by part.
type CQAnswer struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	QuestionID int64      `json:"question_id"`
	Status     string     `json:"status" db:",default"`
	Error      *string    `json:"-"`
	MarkedAt   *time.Time `json:"marked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Parts    []CQAnswerPart `json:"parts,omitzero" model:"has_many"`
	Question *Question      `json:"question,omitzero" model:"belongs_to"`
	User     *User          `json:"user,omitzero" model:"belongs_to"`
}

func (CQAnswer) TableName() string { return "cq_answers" }

// CQ answer statuses.
const (
	CQPending = "pending"
	CQMarked  = "marked"
	CQFailed  = "failed"
)

// CQAnswerPart is one part's answer, the AI's marks and feedback, and the teacher's mark if they changed it.
type CQAnswerPart struct {
	ID           int64     `json:"id"`
	CQAnswerID   int64     `json:"cq_answer_id" db:"cq_answer_id"`
	CQPartID     int64     `json:"cq_part_id" db:"cq_part_id"`
	Answer       *string   `json:"answer"`
	ImagePath    *string   `json:"-"`
	AIMarks      *int      `json:"ai_marks" db:"ai_marks"`
	Read         *string   `json:"read"`
	Missing      *string   `json:"missing"`
	Feedback     *string   `json:"feedback"`
	TeacherMarks *int      `json:"teacher_marks"`
	TeacherID    *int64    `json:"teacher_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	HasImage bool    `json:"has_image" db:"-"`
	Part     *CQPart `json:"part,omitzero" model:"belongs_to,foreign_key=cq_part_id"`
}

func (CQAnswerPart) TableName() string { return "cq_answer_parts" }

// Marks is the part's mark: the teacher's when they changed it, otherwise the AI's.
func (p CQAnswerPart) Marks() *int {
	if p.TeacherMarks != nil {
		return p.TeacherMarks
	}

	return p.AIMarks
}
