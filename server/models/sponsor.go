package models

import (
	"time"

	"go.laravel.com/db"
)

// Sponsor is a company or foundation that supports Prostuti, credited with its logo and link on the public pages of the
// groups it supports. It never shows inside practice screens or for Class 1–5.
type Sponsor struct {
	ID        int64             `json:"id"`
	Name      string            `json:"name"`
	LogoPath  *string           `json:"logo_path"`
	Link      string            `json:"link"`
	Tracks    db.JSON[[]string] `json:"tracks"`
	Active    bool              `json:"active"`
	CreatedBy *int64            `json:"created_by"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`

	// Logo is the logo's address, filled in for pages.
	Logo string `json:"logo" db:"-"`
}
