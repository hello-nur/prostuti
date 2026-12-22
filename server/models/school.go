package models

import "time"

var SchoolTypes = []string{"school", "college", "madrasah", "university", "other"}

type School struct {
	ID         int64     `json:"id"`
	NameEn     string    `json:"name_en"`
	NameBn     string    `json:"name_bn"`
	EIIN       *string   `json:"eiin" db:"eiin"`
	Type       string    `json:"type" db:",default"`
	DivisionID *int64    `json:"division_id"`
	DistrictID *int64    `json:"district_id"`
	UpazilaID  *int64    `json:"upazila_id"`
	MetroID    *int64    `json:"metro_id"`
	UnionID    *int64    `json:"union_id"`
	District   string    `json:"district"`
	Upazila    *string   `json:"upazila"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Division    *Division `json:"division,omitzero" model:"belongs_to"`
	DistrictGeo *District `json:"district_geo,omitzero" model:"belongs_to,foreign_key=district_id"`
	UpazilaGeo  *Upazila  `json:"upazila_geo,omitzero" model:"belongs_to,foreign_key=upazila_id"`
	Metro       *Metro    `json:"metro,omitzero" model:"belongs_to,foreign_key=metro_id"`
	Union       *Union    `json:"union,omitzero" model:"belongs_to,foreign_key=union_id"`

	StudentsCount *int      `json:"students_count,omitzero" model:"count"`
	Students      []Student `json:"-" model:"has_many"`
}
