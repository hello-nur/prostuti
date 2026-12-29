package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// LabStages are the three ways the 3D lab works: fewer things for SSC, all of them for HSC, and guessing first for a
// score for admission.
var LabStages = []string{"ssc", "hsc", "adm"}

// LabText is a text in English and Bangla.
type LabText [2]string

// LabExperiment is one experiment of the 3D lab. Its key names the scene that plays it.
type LabExperiment struct {
	ID        int64             `json:"id"`
	Key       string            `json:"key"`
	Subject   string            `json:"subject"`
	Name      db.JSON[LabText]  `json:"name"`
	Stages    db.JSON[[]string] `json:"stages"`
	On        bool              `json:"on"`
	Sort      int               `json:"sort"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`

	Items []LabItem `json:"items" model:"has_many"`
}

const (
	LabMixture = "mixture"
	// LabViva is a question of the oral exam with its answer, and LabGuide the theory, steps and care of a practical.
	LabViva  = "viva"
	LabGuide = "guide"
)

// LabItem is a substance, a mixture of two or a part that an experiment shows, or a text for its practical exam.
type LabItem struct {
	ID              int64                       `json:"id"`
	LabExperimentID int64                       `json:"-"`
	Kind            string                      `json:"kind"`
	Key             string                      `json:"key"`
	Formula         *string                     `json:"formula"`
	Texts           db.JSON[map[string]LabText] `json:"texts"`
	Look            db.JSON[json.RawMessage]    `json:"look"`
	SSC             bool                        `json:"ssc" db:"ssc"`
	Featured        bool                        `json:"featured"`
	On              bool                        `json:"on"`
	CheckedBy       *int64                      `json:"-"`
	CheckedAt       *time.Time                  `json:"checked_at"`
	Sort            int                         `json:"sort"`
	CreatedAt       time.Time                   `json:"-"`
	UpdatedAt       time.Time                   `json:"-"`

	Checker *User `json:"-" model:"belongs_to,foreign_key=checked_by"`
}
