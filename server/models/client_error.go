package models

import "time"

// ClientError is a crash or JavaScript error the Android app reported.
type ClientError struct {
	ID          int64     `json:"id"`
	UserID      *int64    `json:"user_id"`
	Kind        string    `json:"kind"`
	Message     string    `json:"message"`
	Stack       *string   `json:"stack"`
	Source      *string   `json:"source"`
	AppVersion  int       `json:"app_version" db:",default"`
	VersionName *string   `json:"version_name"`
	Device      *string   `json:"device"`
	CreatedAt   time.Time `json:"created_at"`
}
