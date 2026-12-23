package models

import (
	"time"

	"go.laravel.com/db"
)

// OfficialSource is a page where an education board or NCTB lists its notices or question papers.
type OfficialSource struct {
	ID     int64  `json:"id"`
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	URL    string `json:"url"`
	// Kind is what every item of the page is, or "" when its titles decide.
	Kind string `json:"kind"`
	// Collect is off for sites that programs cannot read; students get a link to them instead.
	Collect bool `json:"collect"`
	Active  bool `json:"active"`
	// HideGuides keeps marking guides, which boards write for examiners, out of the students' list.
	HideGuides bool `json:"hide_guides"`
	Sort       int  `json:"sort"`
	// Problem is why the last check found nothing; nil when it worked.
	CheckedAt *time.Time `json:"checked_at"`
	Problem   *string    `json:"problem"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt time.Time  `json:"-"`
}

// OfficialItem is a notice, exam routine or question paper on an official site.
type OfficialItem struct {
	ID       int64             `json:"id"`
	SourceID int64             `json:"source_id"`
	Kind     string            `json:"kind"`
	Title    string            `json:"title"`
	Link     string            `json:"link"`
	LinkHash string            `json:"-"`
	Levels   db.JSON[[]string] `json:"levels"`
	Year     *int              `json:"year"`
	// PublishedOn is the day on the official page; nil when the page gives none.
	PublishedOn *time.Time `json:"published_on"`
	Hidden      bool       `json:"hidden"`
	CreatedAt   time.Time  `json:"-"`
	UpdatedAt   time.Time  `json:"-"`

	Source *OfficialSource `json:"source,omitzero" model:"belongs_to"`
}
