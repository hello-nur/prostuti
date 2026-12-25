package models

import (
	"time"

	"go.laravel.com/db"
)

// AllBoards stands for one paper that every board used, in a paper link's boards.
const AllBoards = "All boards"

// SomeBoards stands for boards that nobody has noted yet: the page has papers, and the student sees whose on opening it.
const SomeBoards = "Some boards"

// GeneralBoards are the nine boards that hold SSC and HSC.
var GeneralBoards = []string{"Dhaka", "Rajshahi", "Cumilla", "Jashore", "Chattogram", "Barishal", "Sylhet", "Dinajpur", "Mymensingh"}

// PaperLink is a page on another site with the board question papers of one subject and year.
type PaperLink struct {
	ID    int64  `json:"id"`
	Level string `json:"level"`
	// Tracks are the groups that sit the subject; empty means every group.
	Tracks    db.JSON[[]string] `json:"tracks"`
	SubjectEn string            `json:"subject_en"`
	SubjectBn string            `json:"subject_bn"`
	Year      int               `json:"year"`
	// MCQBoards and CQBoards are the boards whose multiple-choice and written papers the page has.
	MCQBoards  db.JSON[[]string] `json:"mcq_boards" db:"mcq_boards"`
	CQBoards   db.JSON[[]string] `json:"cq_boards" db:"cq_boards"`
	SourceName string            `json:"source_name"`
	Link       string            `json:"link"`
	Hidden     bool              `json:"hidden"`
	CreatedAt  time.Time         `json:"-"`
	UpdatedAt  time.Time         `json:"-"`
}
