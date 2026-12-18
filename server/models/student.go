package models

import "time"

// Student holds a student's study details. Their sign-in details stay on User.
type Student struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Level         *string   `json:"level"`
	Track         *string   `json:"track"`
	ClassNo       *int      `json:"class_no"`
	TargetExam    *string   `json:"target_exam"`
	Institution   *string   `json:"institution"`
	District      *string   `json:"district"`
	GuardianPhone *string   `json:"guardian_phone"`
	FriendCode    *string   `json:"friend_code"`
	SchoolID      *int64    `json:"school_id"`
	Findable      bool      `json:"findable" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	User   *User   `json:"user,omitzero" model:"belongs_to"`
	School *School `json:"school,omitzero" model:"belongs_to"`
}
