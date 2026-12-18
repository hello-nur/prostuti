package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type ExamKind string

const (
	// MockExam is a ready-made test that students take whenever they like, ranked as they finish.
	MockExam ExamKind = "mock"
	// LiveExam runs at a fixed time for everyone; answers and ranks open when it ends.
	LiveExam ExamKind = "live"
)

type ExamStatus string

const (
	ExamDraft     ExamStatus = "draft"
	ExamPublished ExamStatus = "published"
)

// Exam is a test an exam manager builds from chosen questions.
type Exam struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Description     *string    `json:"description"`
	Kind            ExamKind   `json:"kind"`
	TrackID         *int64     `json:"track_id"`
	DurationMinutes int        `json:"duration_minutes"`
	NegativeMark    float64    `json:"negative_mark"`
	StartsAt        *time.Time `json:"starts_at"`
	EndsAt          *time.Time `json:"ends_at"`
	Status          ExamStatus `json:"status" db:",default"`
	// ShuffleQuestions and ShuffleOptions give each student their own order; marking follows the option, not its place.
	ShuffleQuestions bool `json:"shuffle_questions" db:",default"`
	ShuffleOptions   bool `json:"shuffle_options" db:",default"`
	// EntryMinutes is how long after the start a student may still begin a live exam; nil means until it ends.
	EntryMinutes *int `json:"entry_minutes"`
	// OneDevice lets a sitting answer from one device at a time; another device must take it over.
	OneDevice        bool       `json:"one_device" db:",default"`
	MeritPublishedAt *time.Time `json:"merit_published_at"`
	MeritPublishedBy *int64     `json:"merit_published_by"`
	CreatedBy        *int64     `json:"created_by"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Track     *Track         `json:"track,omitzero" model:"belongs_to"`
	Questions []ExamQuestion `json:"questions,omitzero" model:"has_many"`

	QuestionsCount *int `json:"questions_count,omitzero" model:"count"`
}

type ExamQuestion struct {
	ID         int64 `json:"id"`
	ExamID     int64 `json:"exam_id"`
	QuestionID int64 `json:"question_id"`
	Position   int   `json:"position"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
}

// IsOpen reports whether students can start the exam now.
func (e *Exam) IsOpen(now time.Time) bool {
	if e.Status != ExamPublished {
		return false
	}
	if e.StartsAt != nil && now.Before(*e.StartsAt) {
		return false
	}

	return e.EndsAt == nil || now.Before(*e.EndsAt)
}

// EntryClosed reports whether it is too late to begin a live exam that limits late entry.
func (e *Exam) EntryClosed(now time.Time) bool {
	if e.Kind != LiveExam || e.EntryMinutes == nil || *e.EntryMinutes <= 0 || e.StartsAt == nil {
		return false
	}

	return now.After(e.StartsAt.Add(time.Duration(*e.EntryMinutes) * time.Minute))
}

// MeritOpen reports whether students may see the exam's ranks: as they finish for mock exams, and for live exams only
// once an exam manager has published the merit list.
func (e *Exam) MeritOpen() bool {
	return e.Kind != LiveExam || e.MeritPublishedAt != nil
}

// ExamMerit is one frozen line of a published merit list.
type ExamMerit struct {
	ID       int64   `json:"id"`
	ExamID   int64   `json:"exam_id"`
	Rank     int     `json:"rank"`
	UserID   *int64  `json:"user_id"`
	Name     string  `json:"name"`
	District *string `json:"district"`
	Score    float64 `json:"score"`
	Correct  int     `json:"correct"`
	Wrong    int     `json:"wrong"`
	Seconds  int     `json:"seconds"`
}

// ResultsOpen reports whether answers and ranks can be shown: right away for mock exams, after the end for live ones.
func (e *Exam) ResultsOpen(now time.Time) bool {
	return e.Kind != LiveExam || e.EndsAt == nil || !now.Before(*e.EndsAt)
}

// Notice is an announcement for students: exam dates, results, routine changes.
type Notice struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Link        *string    `json:"link"`
	Level       *string    `json:"level"`
	Pinned      bool       `json:"pinned"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedBy   *int64     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ResultKind string

const (
	BoardResult     ResultKind = "board"
	BPSCResult      ResultKind = "bpsc"
	JobResult       ResultKind = "job"
	AdmissionResult ResultKind = "admission"
	OtherResult     ResultKind = "other"
)

var ResultKinds = []string{string(BoardResult), string(BPSCResult), string(JobResult), string(AdmissionResult), string(OtherResult)}

// ResultSource is one published exam result: its official link and, when an admin uploaded the result PDF, the roll
// numbers read from it so students can check their own.
type ResultSource struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Kind        ResultKind `json:"kind"`
	OfficialURL *string    `json:"official_url" db:"official_url"`
	ResultDate  *time.Time `json:"result_date"`
	PDFPath     *string    `json:"pdf_path" db:"pdf_path"`
	Note        *string    `json:"note"`
	RollsCount  int        `json:"rolls_count" db:",default"`
	Status      ExamStatus `json:"status" db:",default"`
	CreatedBy   *int64     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ResultRoll struct {
	ID             int64  `json:"id"`
	ResultSourceID int64  `json:"result_source_id"`
	Roll           string `json:"roll"`
}

// SavedResult is a result a student checked and kept in My results.
type SavedResult struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	ResultSourceID *int64    `json:"result_source_id"`
	Title          string    `json:"title"`
	Roll           string    `json:"roll"`
	Outcome        string    `json:"outcome"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func OwnSavedResult(s *SavedResult) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if s.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
