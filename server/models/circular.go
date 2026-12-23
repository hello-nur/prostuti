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
	ID           int64      `json:"id"`
	Kind         string     `json:"kind"`
	TitleEn      string     `json:"title_en"`
	TitleBn      string     `json:"title_bn"`
	Organisation string     `json:"organisation"`
	Slug         string     `json:"slug"`
	Details      *string    `json:"details"`
	ApplyFrom    *time.Time `json:"apply_from"`
	Deadline     time.Time  `json:"deadline"`
	// AdmitCardOn, ExamOn and ResultOn are days in Bangladesh, nil until announced. ExamTime is a time such as 10:00.
	AdmitCardOn *time.Time `json:"admit_card_on"`
	ExamOn      *time.Time `json:"exam_on"`
	ExamTime    *string    `json:"exam_time"`
	ResultOn    *time.Time `json:"result_on"`
	// DatesTentative marks dates that the organisation may still change.
	DatesTentative bool              `json:"dates_tentative" db:",default"`
	Link           string            `json:"link"`
	Tracks         db.JSON[[]string] `json:"tracks"`
	// AdmissionUnitID is the university unit these dates are for, if it is one the site has.
	AdmissionUnitID *int64    `json:"admission_unit_id"`
	Published       bool      `json:"published"`
	CreatedBy       *int64    `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CircularFollow is a student who will take a circular's exam and wants its reminders.
type CircularFollow struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	CircularID int64     `json:"circular_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Path is the circular's public page.
func (c Circular) Path() string {
	return fmt.Sprintf("/circulars/%d-%s", c.ID, c.Slug)
}
