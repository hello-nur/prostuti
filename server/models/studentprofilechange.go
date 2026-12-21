package models

import "time"

const (
	StudentProfileChangePending  = "pending"
	StudentProfileChangeApproved = "approved"
	StudentProfileChangeRejected = "rejected"
	// Applied is a change the student made on their own, within the free changes set in Settings.
	StudentProfileChangeApplied = "applied"
	// Cancelled is a request the student withdrew before an admin reviewed it.
	StudentProfileChangeCancelled = "cancelled"
)

type StudentProfileChange struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	FromTrack   string     `json:"from_track"`
	FromClassNo *int       `json:"from_class_no"`
	ToTrack     string     `json:"to_track"`
	ToClassNo   *int       `json:"to_class_no"`
	Reason      string     `json:"reason"`
	Status      string     `json:"status"`
	ReviewedBy  *int64     `json:"reviewed_by"`
	ReviewNote  *string    `json:"review_note"`
	ReviewedAt  *time.Time `json:"reviewed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	User        *User      `json:"user,omitzero" model:"belongs_to"`
	Reviewer    *User      `json:"reviewer,omitzero" model:"belongs_to,foreign_key=reviewed_by"`
}

// StudentProfileChangeStatuses lists every status in the order admins filter by them.
var StudentProfileChangeStatuses = []string{
	StudentProfileChangePending, StudentProfileChangeApproved, StudentProfileChangeRejected,
	StudentProfileChangeApplied, StudentProfileChangeCancelled,
}
