package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type AttemptMode string

const (
	Practice AttemptMode = "practice"
	Mock     AttemptMode = "mock"
	// ExamMode is a sitting of an exam an exam manager built; the attempt links to it through ExamID.
	ExamMode AttemptMode = "exam"
	// AIPractice is practice on fresh questions the AI writes for the student...
	AIPractice AttemptMode = "ai"
	// Daily is a Daily Dose: the day's short set of review, chapter and mixed questions.
	Daily AttemptMode = "daily"
	// Placement is the short timed test after sign-up that sets a student's first chapter levels.
	Placement AttemptMode = "placement"
	// Challenge is one friend's side of a ten-question challenge; it finishes when the last question is answered.
	ChallengeMode AttemptMode = "challenge"
	// BattleMode is one player's side of a live battle; answers show once it is submitted.
	BattleMode AttemptMode = "battle"
)

const (
	AIPending = "pending"
	AIReady   = "ready"
	AIFailed  = "failed"
)

type AttemptSettings struct {
	SubjectIDs []int64 `json:"subject_ids"`
	ChapterIDs []int64 `json:"chapter_ids"`
	TopicIDs   []int64 `json:"topic_ids,omitempty"`
	Count      int     `json:"count"`
	Difficulty int     `json:"difficulty"`
	Board      string  `json:"board,omitempty"`
	Year       int     `json:"year,omitempty"`
	Language   string  `json:"language,omitempty"`
	// Version is the version the whole set is shown in, when that is not the student's own: admission is Bangla only.
	Version string `json:"version,omitempty"`
	// TemplateID is the mock template the test was built from, with its counts as they were then.
	TemplateID int64          `json:"template_id,omitempty"`
	Parts      []TemplatePart `json:"parts,omitempty"`
}

type Attempt struct {
	ID              int64                    `json:"id"`
	UserID          int64                    `json:"user_id"`
	Mode            AttemptMode              `json:"mode"`
	Title           string                   `json:"title"`
	TrackID         *int64                   `json:"track_id"`
	Settings        db.JSON[AttemptSettings] `json:"settings"`
	DurationSeconds *int                     `json:"duration_seconds"`
	NegativeMark    float64                  `json:"negative_mark"`
	StartedAt       time.Time                `json:"started_at"`
	DeadlineAt      *time.Time               `json:"deadline_at"`
	ExamID          *int64                   `json:"exam_id"`
	// PaperID is the past paper this attempt practises or sits.
	PaperID   *int64  `json:"paper_id"`
	ClientRef *string `json:"-"`
	DeviceID  *string `json:"-"`
	// Exits counts the times the student left the exam screen, as the web page or the app reported it.
	Exits       int        `json:"exits" db:",default"`
	SubmittedAt *time.Time `json:"submitted_at"`
	Total       int        `json:"total"`
	Correct     int        `json:"correct"`
	Wrong       int        `json:"wrong"`
	Score       float64    `json:"score"`
	AIStatus    *string    `json:"ai_status" db:"ai_status"`
	AIError     *string    `json:"ai_error" db:"ai_error"`
	// AIStartedAt and AIReadyAt are when the AI began this set and when it was done.
	AIStartedAt *time.Time `json:"-" db:"ai_started_at"`
	AIReadyAt   *time.Time `json:"-" db:"ai_ready_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Answers []AttemptAnswer `json:"answers,omitzero" model:"has_many"`
}

type AttemptAnswer struct {
	ID         int64      `json:"id"`
	AttemptID  int64      `json:"attempt_id"`
	QuestionID int64      `json:"question_id"`
	Position   int        `json:"position"`
	OptionID   *int64     `json:"option_id"`
	IsCorrect  *bool      `json:"is_correct"`
	AnsweredAt *time.Time `json:"answered_at"`
	// OptionOrder is the order this student sees the options in, when the exam shuffles them.
	OptionOrder *db.JSON[[]int64] `json:"-"`
	// Response is a typed, arranged or paired answer, for questions not answered by picking one option.
	Response *db.JSON[Response] `json:"response"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
}

func (a *Attempt) IsFinished() bool {
	return a.SubmittedAt != nil
}

// RevealsAtOnce reports whether each answer shows right after the student picks it.
func (a *Attempt) RevealsAtOnce() bool {
	return a.Mode != Mock && a.Mode != ExamMode && a.Mode != Placement && a.Mode != BattleMode
}

func (a *Attempt) IsPreparing() bool {
	return a.AIStatus != nil && *a.AIStatus == AIPending
}

// AnswerGrace is how long after the deadline a slow connection may still bring in an answer.
const AnswerGrace = 15 * time.Second

func (a *Attempt) IsExpired(now time.Time) bool {
	return a.DeadlineAt != nil && now.After(a.DeadlineAt.Add(AnswerGrace))
}

func (a *Attempt) Skipped() int {
	return a.Total - a.Correct - a.Wrong
}

func ViewAttempt(a *Attempt) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if a.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// Response is an answer given without picking one option: Order is the option IDs as the student arranged them, Pairs
// the item matched with each option in its own order, and Text what they typed.
type Response struct {
	Order []int64  `json:"order,omitempty"`
	Pairs []string `json:"pairs,omitempty"`
	Text  string   `json:"text,omitempty"`
}
