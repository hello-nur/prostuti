package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// HelpArticle is a help centre page in Bangla and English, such as "How mocks are marked".
type HelpArticle struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Category  string    `json:"category"`
	TitleEn   string    `json:"title_en"`
	TitleBn   string    `json:"title_bn"`
	BodyEn    string    `json:"body_en"`
	BodyBn    string    `json:"body_bn"`
	Published bool      `json:"published"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TicketStatus string

const (
	// TicketOpen waits for staff.
	TicketOpen TicketStatus = "open"
	// TicketWaiting waits for the student to answer a staff reply.
	TicketWaiting TicketStatus = "waiting"
	TicketClosed  TicketStatus = "closed"
)

var TicketStatuses = []string{string(TicketOpen), string(TicketWaiting), string(TicketClosed)}

// TicketCategory is a kind of problem a student can report, with its label in both languages.
type TicketCategory struct {
	Key string `json:"key"`
	En  string `json:"en"`
	Bn  string `json:"bn"`
}

var TicketCategories = []TicketCategory{
	{"account", "Sign-in or account", "সাইন ইন বা অ্যাকাউন্ট"},
	{"question", "A wrong question or answer", "ভুল প্রশ্ন বা উত্তর"},
	{"exam", "Live exam or mock test", "লাইভ পরীক্ষা বা মডেল টেস্ট"},
	{"ai", "AI is not working", "AI কাজ করছে না"},
	{"app", "The app or website is not working", "অ্যাপ বা ওয়েবসাইট কাজ করছে না"},
	{"other", "Something else", "অন্য কিছু"},
}

func TicketCategoryKeys() []string {
	keys := make([]string, len(TicketCategories))
	for i, c := range TicketCategories {
		keys[i] = c.Key
	}

	return keys
}

// SupportTicket is a problem a student reported from the website or the app, or a visitor's message from the contact form.
type SupportTicket struct {
	ID int64 `json:"id"`
	// UserID is nil for a visitor, who left GuestName and GuestContact, a mobile number or email, instead.
	UserID       *int64       `json:"user_id"`
	GuestName    *string      `json:"guest_name,omitempty"`
	GuestContact *string      `json:"guest_contact,omitempty"`
	Category     string       `json:"category"`
	Message      string       `json:"message"`
	Page         *string      `json:"page"`
	AppVersion   *string      `json:"app_version"`
	Status       TicketStatus `json:"status" db:",default"`
	AssignedTo   *int64       `json:"assigned_to"`
	ClosedAt     *time.Time   `json:"closed_at"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`

	User     *User                  `json:"user,omitzero" model:"belongs_to"`
	Assignee *User                  `json:"assignee,omitzero" model:"belongs_to,foreign_key=assigned_to"`
	Messages []SupportTicketMessage `json:"messages,omitzero" model:"has_many"`
}

// SupportTicketMessage is a reply on a ticket, from the student or from staff.
type SupportTicketMessage struct {
	ID              int64     `json:"id"`
	SupportTicketID int64     `json:"support_ticket_id"`
	UserID          *int64    `json:"user_id"`
	FromStaff       bool      `json:"from_staff"`
	Body            string    `json:"body"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// OwnTicket lets students open only their own tickets; others look missing.
func OwnTicket(t *SupportTicket) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if t.UserID == nil || *t.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
