package models

import "time"

type ChatKind string

const (
	// ChatFriends is between two students who are friends.
	ChatFriends ChatKind = "friends"
	// ChatClass is between a teacher and a student of one of their classes, or between an admin and any student.
	ChatClass ChatKind = "class"
	// ChatStaff is between two people who work here, teachers included.
	ChatStaff ChatKind = "staff"
)

// Chat is a private conversation of two people. LowID is the smaller of their user ids, so a pair has one chat of a kind.
type Chat struct {
	ID     int64    `json:"id"`
	Kind   ChatKind `json:"kind"`
	LowID  int64    `json:"low_id"`
	HighID int64    `json:"high_id"`
	// LastAt is when the last message came; a chat nobody wrote in yet has none.
	LastAt    *time.Time `json:"last_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Other is the person on the other side of the chat.
func (c Chat) Other(userID int64) int64 {
	if c.LowID == userID {
		return c.HighID
	}

	return c.LowID
}

// ChatMember is one side of a chat: how far they read, and whether they muted or stopped it.
type ChatMember struct {
	ID     int64 `json:"id"`
	ChatID int64 `json:"chat_id"`
	UserID int64 `json:"user_id"`
	ReadID int64 `json:"read_id" db:",default"`
	Muted  bool  `json:"muted" db:",default"`
	// BlockedAt is when this person stopped messages in the chat. Nobody can write in it until they allow it again.
	BlockedAt *time.Time `json:"blocked_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type ChatMessageKind string

const (
	ChatText  ChatMessageKind = "text"
	ChatReady ChatMessageKind = "ready"
	// ChatWithFile carries a file. Its body is what they wrote with it, which may be nothing.
	ChatWithFile ChatMessageKind = "file"
)

type ChatMessage struct {
	ID     int64           `json:"id"`
	ChatID int64           `json:"chat_id"`
	UserID int64           `json:"user_id"`
	Kind   ChatMessageKind `json:"kind"`
	Body   string          `json:"body"`
	// BodyBn is always empty now: a message stays in the language its writer sent it in. Older apps still ask for it.
	BodyBn *string `json:"body_bn"`
	// EditedAt is when its writer last changed it, and FirstBody what it said at first, for staff who check chats.
	EditedAt  *time.Time `json:"edited_at"`
	FirstBody *string    `json:"-"`
	// HiddenAt keeps a message from the other person until staff have looked at it, and CheckedAt is when they did.
	HiddenAt  *time.Time `json:"hidden_at"`
	CheckedAt *time.Time `json:"checked_at"`
	// Worry marks words about self-harm.
	Worry bool `json:"worry" db:",default"`
	// StaffOpen is whether the chat told its writer that admins can read it. Without that, between friends and between
	// staff, only a reported or worrying message is read.
	StaffOpen bool `json:"-" db:",default"`
	// DeletedAt takes the message out of the chat. Its words stay for staff, in case someone reports the chat.
	DeletedAt *time.Time `json:"deleted_at"`
	// ExpiresAt is when the message is deleted for good; nil keeps it.
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// ChatFile is a photo or another file on a chat message. Its bytes are deleted when its time is over; the row stays with
// the message, so that both people see what became of it.
type ChatFile struct {
	ID            int64  `json:"id"`
	ChatMessageID int64  `json:"chat_message_id"`
	Name          string `json:"name"`
	MIME          string `json:"mime" db:"mime"`
	Size          int    `json:"size"`
	// Width and Height are 0 for anything but a picture.
	Width     int        `json:"width"`
	Height    int        `json:"height"`
	Path      string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	PurgedAt  *time.Time `json:"purged_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// ChatAllowance is what an admin decided for one person about photos and files in chats, over the rule for everyone.
type ChatAllowance struct {
	ID     int64 `json:"id"`
	UserID int64 `json:"user_id"`
	// Files lets them send photos and files, or never.
	Files bool `json:"files"`
	// A nil limit follows their plan.
	FilesPerDay *int      `json:"files_per_day"`
	FileMB      *int      `json:"file_mb" db:"file_mb"`
	FileHours   *int      `json:"file_hours"`
	SetBy       *int64    `json:"set_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
