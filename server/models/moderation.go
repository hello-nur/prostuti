package models

import "time"

// User report statuses.
const (
	UserReportOpen      = "open"
	UserReportWarned    = "warned"
	UserReportBlocked   = "blocked"
	UserReportDismissed = "dismissed"
)

// Places a student can report another from.
var UserReportPlaces = []string{"group", "friends", "challenge", "battle", "leaderboard", "class"}

// UserReport is a student's report on another student, for moderators to warn, block or dismiss.
type UserReport struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	ReportedID int64     `json:"reported_id"`
	Reason     string    `json:"reason"`
	Place      string    `json:"place"`
	Status     string    `json:"status" db:",default"`
	HandledBy  *int64    `json:"handled_by"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	User     *User `json:"user,omitzero" model:"belongs_to"`
	Reported *User `json:"reported,omitzero" model:"belongs_to,foreign_key=reported_id"`
}

// Experiment is an A/B switch: a feature shown to Percent of students, always the same students for the same key.
type Experiment struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Notes     *string   `json:"notes"`
	Percent   int       `json:"percent"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
