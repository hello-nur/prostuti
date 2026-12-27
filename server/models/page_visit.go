package models

import "time"

// PageVisit is one page a student opened. Area is the district or division they opened it from, never an address.
type PageVisit struct {
	ID        int64     `json:"-"`
	UserID    int64     `json:"-"`
	Page      *string   `json:"page"`
	SubjectID *int64    `json:"-"`
	ChapterID *int64    `json:"-"`
	Area      *string   `json:"area"`
	VisitedAt time.Time `json:"visited_at"`
}
