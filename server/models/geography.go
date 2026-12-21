package models

import "time"

// Division is one of Bangladesh's 8 administrative divisions.
type Division struct {
	ID        int64     `json:"id"`
	NameEn    string    `json:"name_en"`
	NameBn    string    `json:"name_bn"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Districts []District `json:"districts,omitzero" model:"has_many"`
}

// District is one of Bangladesh's 64 districts (zila).
type District struct {
	ID         int64     `json:"id"`
	DivisionID int64     `json:"division_id"`
	NameEn     string    `json:"name_en"`
	NameBn     string    `json:"name_bn"`
	Slug       string    `json:"slug"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Division *Division   `json:"division,omitzero" model:"belongs_to"`
	Upazilas []Upazila   `json:"upazilas,omitzero" model:"has_many"`
	Schools  []School    `json:"schools,omitzero" model:"has_many"`
}

// Upazila (thana) is a sub-district administrative unit.
type Upazila struct {
	ID         int64     `json:"id"`
	DistrictID int64     `json:"district_id"`
	NameEn     string    `json:"name_en"`
	NameBn     string    `json:"name_bn"`
	Slug       string    `json:"slug"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	District *District `json:"district,omitzero" model:"belongs_to"`
	Unions   []Union   `json:"unions,omitzero" model:"has_many"`
	Schools  []School  `json:"schools,omitzero" model:"has_many"`
}

// Metro is a city corporation / metropolitan area.
type Metro struct {
	ID        int64     `json:"id"`
	NameEn    string    `json:"name_en"`
	NameBn    string    `json:"name_bn"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Schools []School `json:"schools,omitzero" model:"has_many"`
}

// Union is the smallest rural administrative unit under an upazila.
type Union struct {
	ID         int64     `json:"id"`
	UpazilaID  int64     `json:"upazila_id"`
	NameEn     string    `json:"name_en"`
	NameBn     string    `json:"name_bn"`
	Slug       string    `json:"slug"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Upazila *Upazila `json:"upazila,omitzero" model:"belongs_to"`
	Schools []School `json:"schools,omitzero" model:"has_many"`
}
