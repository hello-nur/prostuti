package models

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"time"
)

// ChapterReading is the text of a chapter that students read like a book, in one version. Body is short Markdown: the
// opening comes first and "## " starts a lesson.
type ChapterReading struct {
	ID        int64  `json:"id"`
	ChapterID int64  `json:"chapter_id"`
	Version   string `json:"version"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
	// ByAI is whether the AI wrote the text and nobody has saved it since.
	ByAI      bool   `json:"by_ai" db:"by_ai,default"`
	UpdatedBy *int64 `json:"-"`
	// FileSum is the FileSum of the text that the project's files gave this chapter last.
	FileSum   *string   `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FileSum is the fingerprint of a chapter's text, to tell whether anyone changed it since it came from its file.
func FileSum(body string) string {
	sum := sha256.Sum256([]byte(body))

	return hex.EncodeToString(sum[:])
}

// FollowsFile reports whether nobody has written in the text since it came from its file. Staff may have published it.
func (c ChapterReading) FollowsFile() bool {
	return c.UpdatedBy == nil || c.FileSum != nil && *c.FileSum == FileSum(c.Body)
}

// Lessons are the names of the text's sections, in order. bookLessons in bookText.ts finds the same ones.
func (c ChapterReading) Lessons() []string {
	lessons := []string{}
	for line := range strings.Lines(c.Body) {
		if name, ok := strings.CutPrefix(line, "## "); ok && strings.TrimSpace(name) != "" {
			lessons = append(lessons, strings.TrimSpace(name))
		}
	}

	return lessons
}

var drawing = regexp.MustCompile(`(?s)<svg.*?</svg>`)

// Facts is the text without the drawings in it, for writing questions from.
func (c ChapterReading) Facts() string {
	return drawing.ReplaceAllString(c.Body, "")
}

// ChapterNote is what the AI noted down, in its own words, from the chapter's pages of the textbook. Questions are written
// from it. Lessons are written from it too. It is never shown to students or staff.
type ChapterNote struct {
	ID        int64         `json:"-"`
	ChapterID int64         `json:"-"`
	BookURL   string        `json:"-"`
	FromPage  int           `json:"-"`
	ToPage    int           `json:"-"`
	ReadTo    int           `json:"-"`
	Body      string        `json:"-"`
	Status    AIBatchStatus `json:"-" db:",default"`
	Error     *string       `json:"-"`
	CreatedAt time.Time     `json:"-"`
	UpdatedAt time.Time     `json:"-"`
}

// Of reports whether the notes come from these pages, and not from pages set before.
func (n ChapterNote) Of(p BookPages) bool {
	return n.BookURL == p.URL && n.FromPage == p.From && n.ToPage == p.To
}

// LessonDraft is a chapter whose lessons staff asked the AI to write.
type LessonDraft struct {
	ID        int64         `json:"-"`
	ChapterID int64         `json:"-"`
	UserID    *int64        `json:"-"`
	Status    AIBatchStatus `json:"status" db:",default"`
	Error     *string       `json:"error"`
	// Tries counts the times that the AI was too busy to work on it.
	Tries     int       `json:"-" db:",default"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// Book is a subject's official textbook in one version.
type Book struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	// MB is the file's size in megabytes, 0 when it is not known.
	MB int `json:"mb"`
	// Copy names our own copy of the file, and changes when the file is replaced. It is "" without a copy.
	Copy string `json:"copy"`
	// Cut is how many pages the copy was cut into, each a small file of its own, or 0 while it was not.
	Cut int `json:"cut"`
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

// OneBook tells whether both versions share one textbook file.
func (s Subject) OneBook() bool {
	return s.BookBn != nil && s.BookEn != nil && *s.BookBn == *s.BookEn
}

// BooksFolder is where we keep our own copies of textbooks on the default disk.
const BooksFolder = "books"

// BookFile names the copy of a version's textbook, such as "ssc_bio-bn.pdf". A file that both versions share is kept
// once, under Bangla.
func (s Subject) BookFile(version string) string {
	if s.OneBook() {
		version = BanglaVersion
	}

	return s.Slug + "-" + version + ".pdf"
}

// BookCopy is where the copy of a version's textbook is kept.
func (s Subject) BookCopy(version string) string {
	return BooksFolder + "/" + s.BookFile(version)
}

// driveFile matches a Google Drive file, the only kind of book the site can show page by page.
var driveFile = regexp.MustCompile(`^https://drive\.google\.com/file/d/([\w-]+)`)

// DriveID is the book's file on Google Drive, or "".
func (b Book) DriveID() string {
	if m := driveFile.FindStringSubmatch(b.URL); m != nil {
		return m[1]
	}

	return ""
}

// BookPages are a chapter's pages in one textbook file, counted from the first page of the PDF.
type BookPages struct {
	Book
	From int `json:"from"`
	To   int `json:"to"`
}

// BookPages is where the chapter is in the subject's textbook: in the given version's book when its pages are known
// there, else in the other version's, else nil.
func (c Chapter) BookPages(s Subject, version string) *BookPages {
	shared := s.OneVersion || s.OneBook()
	for _, b := range s.Books(version) {
		if b.DriveID() == "" {
			continue
		}
		from, to := c.BookBnFrom, c.BookBnTo
		if b.Version == EnglishVersion && !(shared && c.BookEnFrom == nil) {
			from, to = c.BookEnFrom, c.BookEnTo
		}
		if from != nil && to != nil {
			return &BookPages{Book: b, From: *from, To: *to}
		}
	}

	return nil
}

// QuestionPages are the textbook pages that questions for the chapter are written from, or nil: the Bangla book's, or the
// only book's in a subject that has one version.
func (c Chapter) QuestionPages(s Subject) *BookPages {
	p := c.BookPages(s, BanglaVersion)
	if p == nil || p.Version != BanglaVersion && !s.OneVersion {
		return nil
	}

	return p
}

// ForApp is the chapter's number in the Android app, whose own chapter list keeps the numbers it was released with.
func (c Chapter) ForApp() int {
	if c.AppNumber != nil {
		return *c.AppNumber
	}

	return c.Number
}

// AppNumberSQL is ForApp for queries on the chapters table.
const AppNumberSQL = "coalesce(app_number, number)"
