package models

import "time"

// ChapterReading is the text of a chapter that students read like a book, in one version. Body is short Markdown: the
// opening comes first, "## " starts a section on a new page and "---" turns the page inside a section.
type ChapterReading struct {
	ID        int64     `json:"id"`
	ChapterID int64     `json:"chapter_id"`
	Version   string    `json:"version"`
	Body      string    `json:"body"`
	Published bool      `json:"published"`
	UpdatedBy *int64    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Book is the address of the subject's textbook in the given version, or in the other one when only that is known.
func (s Subject) Book(version string) string {
	first, second := s.BookBn, s.BookEn
	if version == EnglishVersion {
		first, second = second, first
	}
	for _, address := range []*string{first, second} {
		if address != nil {
			return *address
		}
	}

	return ""
}
