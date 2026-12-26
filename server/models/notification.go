package models

import (
	"time"

	"go.laravel.com/db"
)

// Kinds of inbox message. People may turn off reminders, news, social and classes, but not the rest.
const (
	NoteReminder = "reminder"
	NoteNews     = "news"
	NoteSocial   = "social"
	NoteClasses  = "classes"
	NoteAccount  = "account"
	// NoteSupport is an answer to a problem the person reported.
	NoteSupport = "support"
	// NoteStaff is work for one staff member, such as an answer on a report assigned to them.
	NoteStaff = "staff"
	// NoteAI says that something the student asked the AI for is ready.
	NoteAI = "ai"
	// NoteChat is a new private message.
	NoteChat = "chat"
)

// PushSubscription is one phone (a Firebase token) or browser (a web push endpoint) that receives notifications.
type PushSubscription struct {
	ID        int64                       `json:"id"`
	UserID    int64                       `json:"user_id"`
	Platform  string                      `json:"platform"`
	Endpoint  string                      `json:"-"`
	Keys      *db.JSON[map[string]string] `json:"-"`
	CreatedAt time.Time                   `json:"created_at"`
	UpdatedAt time.Time                   `json:"updated_at"`
}

// NotificationPrefs are a student's choices; a student without a row has the defaults.
type NotificationPrefs struct {
	ID           int64     `json:"-"`
	UserID       int64     `json:"-"`
	ReminderTime *string   `json:"reminder_time"`
	Reminders    bool      `json:"reminders"`
	News         bool      `json:"news"`
	Social       bool      `json:"social"`
	Classes      bool      `json:"classes"`
	Push         bool      `json:"push"`
	Email        bool      `json:"email"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

// Allows reports whether the student wants messages of a kind.
func (p NotificationPrefs) Allows(kind string) bool {
	switch kind {
	case NoteReminder:
		return p.Reminders
	case NoteNews:
		return p.News
	case NoteSocial, NoteChat:
		return p.Social
	case NoteClasses:
		return p.Classes
	}

	return true
}

// Audience is who a campaign goes to; an empty list means everyone.
type Audience struct {
	Levels    []string `json:"levels"`
	Tracks    []string `json:"tracks"`
	Districts []string `json:"districts"`
	Schools   []int64  `json:"schools"`
}

type Campaign struct {
	ID         int64             `json:"id"`
	TitleEn    string            `json:"title_en"`
	TitleBn    string            `json:"title_bn"`
	BodyEn     string            `json:"body_en"`
	BodyBn     string            `json:"body_bn"`
	URL        *string           `json:"url"`
	Audience   db.JSON[Audience] `json:"audience"`
	SendAt     time.Time         `json:"send_at"`
	SentAt     *time.Time        `json:"sent_at"`
	Recipients int               `json:"recipients" db:",default"`
	CreatedBy  *int64            `json:"created_by"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`

	Creator *User `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}

// InboxMessage is one notification for a student, parent, teacher or other staff member, also sent as a push or email
// when it is due.
type InboxMessage struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"-"`
	Kind        string     `json:"kind"`
	TitleEn     string     `json:"title_en"`
	TitleBn     string     `json:"title_bn"`
	BodyEn      string     `json:"body_en"`
	BodyBn      string     `json:"body_bn"`
	URL         *string    `json:"url"`
	CampaignID  *int64     `json:"-"`
	Dedupe      *string    `json:"-"`
	DeliverAt   time.Time  `json:"-"`
	DeliveredAt *time.Time `json:"-"`
	ReadAt      *time.Time `json:"read_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"-"`
}
