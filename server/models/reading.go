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

// Book is a subject's official textbook in one version.
type Book struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	// MB is the file's size in megabytes, 0 when it is not known.
	MB int `json:"mb"`
}

// Books are the subject's textbooks, the given version's first. A book that both versions share comes once.
func (s Subject) Books(version string) []Book {
	books := []Book{}
	add := func(version string, address *string, mb *int) {
		if address == nil || *address == "" || len(books) > 0 && books[0].URL == *address {
			return
		}
		b := Book{Version: version, URL: *address}
		if mb != nil {
			b.MB = *mb
		}
		books = append(books, b)
	}
	if version == EnglishVersion {
		add(EnglishVersion, s.BookEn, s.BookEnMB)
		add(BanglaVersion, s.BookBn, s.BookBnMB)
	} else {
		add(BanglaVersion, s.BookBn, s.BookBnMB)
		add(EnglishVersion, s.BookEn, s.BookEnMB)
	}

	return books
}
