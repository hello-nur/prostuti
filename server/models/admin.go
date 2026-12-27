package models

import (
	"time"

	"go.laravel.com/db"
)

// Setting is one group of settings that admins change in the panel. Value is ciphertext because it holds API keys.
type Setting struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Value     string    `json:"-"`
	UpdatedBy *int64    `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AuditLog records who changed what in the admin panel.
type AuditLog struct {
	ID          int64                    `json:"id"`
	UserID      *int64                   `json:"user_id"`
	Action      string                   `json:"action"`
	SubjectType *string                  `json:"subject_type"`
	SubjectID   *int64                   `json:"subject_id"`
	Changes     *db.JSON[map[string]any] `json:"changes"`
	IP          *string                  `json:"ip" db:"ip"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`

	// URL is where the record is edited, when the list links to it.
	URL string `json:"url,omitzero" db:"-"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
