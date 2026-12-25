package models

import (
	"time"

	"go.laravel.com/db"
)

// TeacherPaper is a question paper a teacher made from the question bank to print for their class.
type TeacherPaper struct {
	ID        int64  `json:"id"`
	TeacherID int64  `json:"-"`
	LevelID   *int64 `json:"level_id"`
	SubjectID int64  `json:"subject_id"`
	School    string `json:"school"`
	Title     string `json:"title"`
	// ChapterIDs is empty for the whole book.
	ChapterIDs  db.JSON[[]int64] `json:"-" db:"chapter_ids"`
	QuestionIDs db.JSON[[]int64] `json:"-" db:"question_ids"`
	// Version is the language the paper is printed in, Bangla or English.
	Version   string    `json:"version"`
	Minutes   int       `json:"minutes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Level   *Level   `json:"level,omitzero" model:"belongs_to"`
	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}
