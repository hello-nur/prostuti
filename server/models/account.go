package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/str"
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
	ID     int64  `json:"id"`
	UserID int64  `json:"-"`
	ChatID *int64 `json:"chat_id"`
	Role   string `json:"role"`
	// Bookmarked keeps a tutor answer in the student's saved answers.
	Bookmarked bool       `json:"bookmarked" db:",default"`
	Content    string     `json:"content"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	Chat       *TutorChat `json:"chat,omitzero" model:"belongs_to"`
}

// NewTutorChatTitle names a chat started without a subject or topic, until its first question names it.
const NewTutorChatTitle = "New chat"

// TutorChat is one of a student's conversations with the AI tutor, kept apart by subject or topic.
type TutorChat struct {
	ID     int64 `json:"-"`
	UserID int64 `json:"-"`
	// UUID is the chat's random id in links, so one chat's address says nothing about another's.
	UUID string `json:"uuid" db:"uuid"`
	// Subject is a subject slug, or nil for a general chat.
	Subject    *string `json:"subject"`
	Topic      *string `json:"topic"`
	Title      string  `json:"title"`
	Bookmarked bool    `json:"bookmarked" db:",default"`
	// ShareToken is the random part of the chat's share link, or nil when the chat is not shared.
	ShareToken *string    `json:"share_token"`
	SharedAt   *time.Time `json:"shared_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (TutorChat) RouteKeyName() string { return "uuid" }

// NewTutorChat starts a chat for the student, with a fresh random id for its links.
func NewTutorChat(userID int64) TutorChat {
	return TutorChat{UserID: userID, UUID: str.UUID(), Title: NewTutorChatTitle}
}

// AIKey is a student's own Groq or Gemini key, used for their tutor chats, and their AI sets when they say so,
// instead of the site's key.
// Keys are stored encrypted and never sent back to the browser.
type AIKey struct {
	ID        int64                    `json:"-"`
	UserID    int64                    `json:"-"`
	GroqKey   *crypt.Encrypted[string] `json:"-"`
	GeminiKey *crypt.Encrypted[string] `json:"-"`
	// ForSets lets the key also write the student's own AI practice sets and tests.
	ForSets   bool      `json:"-" db:",default"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

func (AIKey) TableName() string { return "ai_keys" }

// Groq returns the Groq key, or "" when none is saved.
func (k AIKey) Groq() string {
	if k.GroqKey == nil {
		return ""
	}

	return k.GroqKey.Value
}

// Gemini returns the Gemini key, or "" when none is saved.
func (k AIKey) Gemini() string {
	if k.GeminiKey == nil {
		return ""
	}

	return k.GeminiKey.Value
}
