package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// APIToken lets the Android app act for a user. Only the token's SHA-256 hash is stored.
type APIToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (APIToken) TableName() string {
	return "api_tokens"
}

// PhoneCode is a one-time sign-in code sent by SMS. Only the code's hash is stored.
type PhoneCode struct {
	ID        int64      `json:"id"`
	Phone     string     `json:"phone"`
	CodeHash  string     `json:"-"`
	Attempts  int        `json:"attempts" db:",default"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	IP        *string    `json:"ip" db:"ip"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Bookmark is a question a student saved, with an optional note of their own.
type Bookmark struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	QuestionID int64     `json:"question_id"`
	Note       *string   `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
}

func EditBookmark(b *Bookmark) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if b.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// TutorMessage is one turn of a student's chat with the AI tutor.
type TutorMessage struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
