package models

import "time"

// AskedPaper is a real board paper whose topics the AI noted from a page on the web. Its questions are not kept.
type AskedPaper struct {
	ID        int64         `json:"id"`
	SubjectID int64         `json:"subject_id"`
	Exam      string        `json:"exam"`
	Board     string        `json:"board"`
	Year      int           `json:"year"`
	Status    AIBatchStatus `json:"status"`
	URL       *string       `json:"url" db:"url"`
	Title     *string       `json:"title"`
	Error     *string       `json:"error"`
	// TriedAt is when the AI was last sent to look for it.
	TriedAt time.Time `json:"tried_at"`
	// Hidden papers count for nothing, such as one whose page turned out to be wrong.
	Hidden    bool      `json:"hidden"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

// AskedTopic is an idea of a chapter that board papers asked about.
type AskedTopic struct {
	ID        int64  `json:"id"`
	ChapterID int64  `json:"chapter_id"`
	Name      string `json:"name"`
	// Hidden topics get no questions and no tag, and stay hidden when another paper asks them.
	Hidden    bool      `json:"hidden"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
