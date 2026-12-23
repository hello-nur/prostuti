package models

import (
	"time"

	"go.laravel.com/db"
)

// Snap is a photographed question the AI explained, with similar questions to practise.
type Snap struct {
	ID          int64                `json:"id"`
	UserID      int64                `json:"-"`
	ImagePath   string               `json:"-"`
	Language    string               `json:"language" db:",default"`
	Status      string               `json:"status" db:",default"`
	Read        *string              `json:"read"`
	Steps       *string              `json:"steps"`
	Answer      *string              `json:"answer"`
	SubjectID   *int64               `json:"subject_id"`
	ChapterID   *int64               `json:"chapter_id"`
	Similar     *db.JSON[[]SnapItem] `json:"similar"`
	Error       *string              `json:"-"`
	AIStartedAt *time.Time           `json:"-"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
	Chapter *Chapter `json:"chapter,omitzero" model:"belongs_to"`
}

// Snap statuses.
const (
	SnapPending = "pending"
	SnapDone    = "done"
	SnapFailed  = "failed"
)

// SnapItem is one similar question. Unreviewed marks one the AI wrote that no teacher has checked.
type SnapItem struct {
	QuestionID  *int64   `json:"question_id,omitempty"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	Explanation string   `json:"explanation,omitempty"`
	Unreviewed  bool     `json:"unreviewed"`
}
