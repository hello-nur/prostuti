package models

import "time"

// QuestionPack is a collection of questions that others made and we may use, uploaded as one file.
type QuestionPack struct {
	ID     int64         `json:"id"`
	Slug   string        `json:"slug"`
	Title  string        `json:"title"`
	Credit string        `json:"credit"`
	URL    string        `json:"url" db:"url"`
	Status AIBatchStatus `json:"status" db:",default"`
	// Total is how many questions the file holds and Read how many of them were looked at.
	Total int `json:"total" db:",default"`
	Read  int `json:"read" db:",default"`
	// Added were saved, Repeats were left out because we have them, and Unfit because their chapter or options are missing.
	Added   int `json:"added" db:",default"`
	Repeats int `json:"repeats" db:",default"`
	Unfit   int `json:"unfit" db:",default"`
	// Explained got their explanation from the file after they were saved without one.
	Explained int `json:"explained" db:",default"`
	// Corrected got the text or answer that the file corrects.
	Corrected int        `json:"corrected" db:",default"`
	Error     *string    `json:"error"`
	HiddenAt  *time.Time `json:"hidden_at"`
	CreatedBy *int64     `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// File is where the pack waits on the private disk until it is read.
func (p QuestionPack) File() string { return "packs/" + p.Slug + ".jsonl.gz" }
