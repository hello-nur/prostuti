package models

import "time"

// LegalText is a version of the privacy policy or the terms of use that an admin saved. The newest one of a page shows.
type LegalText struct {
	ID        int64     `json:"id"`
	Page      string    `json:"page"`
	BodyEn    string    `json:"body_en"`
	BodyBn    string    `json:"body_bn"`
	UserID    *int64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`

	User *User `json:"-" model:"belongs_to"`
}
