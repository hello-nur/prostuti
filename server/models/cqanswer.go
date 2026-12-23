package models

import (
	"time"

	"go.laravel.com/db"
)

// CQAnswer is a student's written answer to a creative question, marked part by part.
type CQAnswer struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	QuestionID  int64      `json:"question_id"`
	Status      string     `json:"status" db:",default"`
	Error       *string    `json:"-"`
	AIStartedAt *time.Time `json:"-"`
	MarkedAt    *time.Time `json:"marked_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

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

// IELTS writing statuses.
const (
	WritingPending = "pending"
	WritingScored  = "scored"
	WritingFailed  = "failed"
)

// Bands are the four public IELTS Writing criteria, each 0 to 9, and the overall band in half bands.
type Bands struct {
	Task      float64 `json:"task"`
	Coherence float64 `json:"coherence"`
	Lexical   float64 `json:"lexical"`
	Grammar   float64 `json:"grammar"`
	Overall   float64 `json:"overall"`
}

// IELTSWriting is a student's answer to an IELTS Writing task, with the AI's bands and feedback.
type IELTSWriting struct {
	ID          int64           `json:"id"`
	UserID      int64           `json:"user_id"`
	QuestionID  int64           `json:"question_id"`
	Task        int             `json:"task"`
	Essay       string          `json:"essay"`
	Words       int             `json:"words"`
	Status      string          `json:"status" db:",default"`
	Bands       *db.JSON[Bands] `json:"bands"`
	FeedbackEn  *string         `json:"feedback_en"`
	FeedbackBn  *string         `json:"feedback_bn"`
	Error       *string         `json:"-"`
	AIStartedAt *time.Time      `json:"-"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
}

func (IELTSWriting) TableName() string {
	return "ielts_writings"
}

// IELTS Speaking statuses: the student records answers, then the AI transcribes and scores them.
const (
	SpeakingRecording = "recording"
	SpeakingPending   = "pending"
	SpeakingScored    = "scored"
	SpeakingFailed    = "failed"
)

// SpeakingBands are the four public IELTS Speaking criteria, each 0 to 9, and the overall band in half bands.
type SpeakingBands struct {
	Fluency       float64 `json:"fluency"`
	Lexical       float64 `json:"lexical"`
	Grammar       float64 `json:"grammar"`
	Pronunciation float64 `json:"pronunciation"`
	Overall       float64 `json:"overall"`
}

// IELTSSpeaking is one Speaking practice test in three parts, like the real test.
type IELTSSpeaking struct {
	ID          int64                   `json:"id"`
	UserID      int64                   `json:"user_id"`
	Status      string                  `json:"status" db:",default"`
	Keep        bool                    `json:"keep" db:",default"`
	Bands       *db.JSON[SpeakingBands] `json:"bands"`
	FeedbackEn  *string                 `json:"feedback_en"`
	FeedbackBn  *string                 `json:"feedback_bn"`
	Error       *string                 `json:"-"`
	AIStartedAt *time.Time              `json:"-"`
	ScoredAt    *time.Time              `json:"scored_at"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`

	Answers []SpeakingAnswer `json:"answers,omitzero" model:"has_many,foreign_key=ielts_speaking_id"`
}

func (IELTSSpeaking) TableName() string { return "ielts_speakings" }

// SpeakingAnswer is one question of a Speaking test with the student's recording and its transcript.
type SpeakingAnswer struct {
	ID              int64     `json:"id"`
	IELTSSpeakingID int64     `json:"ielts_speaking_id" db:"ielts_speaking_id"`
	QuestionID      int64     `json:"question_id"`
	Part            int       `json:"part"`
	Position        int       `json:"position"`
	AudioPath       *string   `json:"-"`
	Transcript      *string   `json:"transcript"`
	Seconds         float64   `json:"seconds" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Recorded tells the page an answer has a recording without giving its private path.
	Recorded bool      `json:"recorded" db:"-"`
	Question *Question `json:"question,omitzero" model:"belongs_to"`
}

func (SpeakingAnswer) TableName() string { return "ielts_speaking_answers" }
