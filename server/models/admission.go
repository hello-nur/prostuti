package models

import (
	"slices"
	"time"

	"go.laravel.com/db"
)

// AdmissionUnit is one unit of a university's admission test, such as unit A of Dhaka University. Its texts are in
// Bangla only, like the whole admission section.
type AdmissionUnit struct {
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	University string `json:"university"`
	Short      string `json:"short"`
	Name       string `json:"name"`
	// Institution and Unit match the site's own past papers, such as DU and A.
	Institution string            `json:"institution"`
	Unit        *string           `json:"unit"`
	Subjects    db.JSON[[]string] `json:"subjects"`
	// Tracks are the groups whose subjects the unit tests.
	Tracks       db.JSON[[]string] `json:"tracks"`
	Questions    int               `json:"questions"`
	Minutes      int               `json:"minutes"`
	NegativeMark float64           `json:"negative_mark"`
	// Split is how many questions the circular gives each subject, by slug. It is empty when that is not known.
	Split      db.JSON[map[string]int] `json:"split" db:",default"`
	Link       string                  `json:"link"`
	SourceName *string                 `json:"source_name"`
	SourceLink *string                 `json:"source_link"`
	Sort       int                     `json:"sort"`
	Active     bool                    `json:"active"`
	CreatedAt  time.Time               `json:"created_at"`
	UpdatedAt  time.Time               `json:"updated_at"`

	Papers []AdmissionPaper `json:"papers,omitzero" model:"has_many"`
}

// BankOnly reports whether the unit's practice and mock tests leave out questions the AI wrote: units open to an Arts group.
func (u *AdmissionUnit) BankOnly() bool {
	return slices.ContainsFunc(u.Tracks.V, func(track string) bool { return slices.Contains(bankOnlyTracks, track) })
}

// AdmissionPaper is a unit's past paper: what it holds and where it was read, never its questions.
type AdmissionPaper struct {
	ID              int64 `json:"id"`
	AdmissionUnitID int64 `json:"admission_unit_id"`
	// Session is such as 2025-26, nil for a page with many years together.
	Session    *string `json:"session"`
	Title      *string `json:"title"`
	Questions  *int    `json:"questions"`
	SourceName string  `json:"source_name"`
	Link       string  `json:"link"`
	Seed       *string `json:"-"`
	// Pattern is how many questions the paper asked from each chapter; a part with no chapter is about the whole subject.
	// It is empty when nobody has counted the paper. Counts are close, not exact.
	Pattern db.JSON[[]TemplatePart] `json:"-" db:",default"`
	// Counted is the number of questions in Pattern, set for staff only.
	Counted   int       `json:"counted" db:"-"`
	Hidden    bool      `json:"hidden" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Title is the unit's short name with its university's, such as "ঢাবি A ইউনিট (বিজ্ঞান)".
func (u AdmissionUnit) Title() string {
	return u.Short + " " + u.Name
}
