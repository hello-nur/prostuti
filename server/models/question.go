package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type QuestionStatus string

const (
	Draft     QuestionStatus = "draft"
	InReview  QuestionStatus = "review"
	Published QuestionStatus = "published"
	Hidden    QuestionStatus = "hidden"
	Rejected  QuestionStatus = "rejected"
)

var QuestionStatuses = []QuestionStatus{Draft, InReview, Published, Hidden, Rejected}

type Origin string

const (
	FromManual Origin = "manual"
	FromImport Origin = "import"
	FromAI     Origin = "ai"
	FromBoard  Origin = "board"
	FromBank   Origin = "bank"
)

// Open reports at which a published question is hidden until a reviewer checks it...
const HideAtReports = 3

type Question struct {
	ID            int64          `json:"id"`
	SubjectID     int64          `json:"subject_id"`
	ChapterID     int64          `json:"chapter_id"`
	TopicID       *int64         `json:"topic_id"`
	Type          string         `json:"type" db:",default"`
	Stem          string         `json:"stem"`
	Explanation   *string        `json:"explanation"`
	Difficulty    int            `json:"difficulty" db:",default"`
	Language      string         `json:"language" db:",default"`
	Status        QuestionStatus `json:"status" db:",default"`
	Origin        Origin         `json:"origin" db:",default"`
	SourceNote    *string        `json:"source_note"`
	ExaminerNote  *string        `json:"examiner_note"`
	CreatedBy     *int64         `json:"created_by"`
	ReviewedBy    *int64         `json:"reviewed_by"`
	ReportCount   int            `json:"report_count" db:",default"`
	AnsweredCount int            `json:"answered_count" db:",default"`
	CorrectCount  int            `json:"correct_count" db:",default"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`

	Options []QuestionOption `json:"options,omitzero" model:"has_many"`
	Subject *Subject         `json:"subject,omitzero" model:"belongs_to"`
	Chapter *Chapter         `json:"chapter,omitzero" model:"belongs_to"`
	Creator *User            `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}

type QuestionOption struct {
	ID         int64  `json:"id"`
	QuestionID int64  `json:"question_id"`
	Position   int    `json:"position"`
	Text       string `json:"text"`
	IsCorrect  bool   `json:"is_correct"`
}

func (q *Question) CorrectOption() *QuestionOption {
	for i := range q.Options {
		if q.Options[i].IsCorrect {
			return &q.Options[i]
		}
	}

	return nil
}

func EditQuestion(q *Question) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.CanReview() {
			return nil
		}

		own := q.CreatedBy != nil && *q.CreatedBy == user.ID
		return auth.Allow(user.Role == Teacher && own && q.Status != Published)
	}
}
