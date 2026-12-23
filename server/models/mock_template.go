package models

import (
	"time"

	"go.laravel.com/db"
)

// TemplatePart is one subject of a mock template and how many questions it gets.
type TemplatePart struct {
	SubjectID int64 `json:"subject_id"`
	Count     int   `json:"count"`
	// ChapterIDs narrow the subject to some chapters; none means all of it.
	ChapterIDs []int64 `json:"chapter_ids,omitempty"`
}

// MockTemplate is a ready-made mock test that matches a real paper, such as the BCS preliminary's subject weights.
type MockTemplate struct {
	ID              int64                   `json:"id"`
	Slug            *string                 `json:"slug"`
	TrackID         *int64                  `json:"track_id"`
	NameEn          string                  `json:"name_en"`
	NameBn          string                  `json:"name_bn"`
	DurationMinutes int                     `json:"duration_minutes"`
	NegativeMark    float64                 `json:"negative_mark"`
	Distribution    db.JSON[[]TemplatePart] `json:"distribution"`
	Active          bool                    `json:"active" db:",default"`
	Sort            int                     `json:"sort" db:",default"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`

	Track *Track `json:"track,omitzero" model:"belongs_to"`
}

// Total is how many questions a mock from this template has.
func (t *MockTemplate) Total() int {
	n := 0
	for _, p := range t.Distribution.V {
		n += p.Count
	}

	return n
}
