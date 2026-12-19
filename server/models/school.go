package models

import "time"

var SchoolTypes = []string{"school", "college", "madrasah", "university", "other"}

type School struct {
	ID        int64     `json:"id"`
	NameEn    string    `json:"name_en"`
	NameBn    string    `json:"name_bn"`
	EIIN      *string   `json:"eiin" db:"eiin"`
	Type      string    `json:"type" db:",default"`
	District  string    `json:"district"`
	Upazila   *string   `json:"upazila"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	StudentsCount *int      `json:"students_count,omitzero" model:"count"`
	Students      []Student `json:"-" model:"has_many"`
}
