package models

import (
	"fmt"
	"time"

	"go.laravel.com/db"
)

// Circular kinds.
const (
	CircularAdmission = "admission"
	CircularJob       = "job"
)

// Circular is an admission or job circular: who is hiring or admitting, when applications open and close, and the
// official link. Tracks are the groups it is for; none means everyone.
type Circular struct {
	ID           int64             `json:"id"`
	Kind         string            `json:"kind"`
	TitleEn      string            `json:"title_en"`
	TitleBn      string            `json:"title_bn"`
	Organisation string            `json:"organisation"`
	Slug         string            `json:"slug"`
	Details      *string           `json:"details"`
	ApplyFrom    *time.Time        `json:"apply_from"`
	Deadline     time.Time         `json:"deadline"`
	Link         string            `json:"link"`
	Tracks       db.JSON[[]string] `json:"tracks"`
	Published    bool              `json:"published"`
	CreatedBy    *int64            `json:"created_by"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// Path is the circular's public page.
func (c Circular) Path() string {
	return fmt.Sprintf("/circulars/%d-%s", c.ID, c.Slug)
}
