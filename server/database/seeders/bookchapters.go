package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// bookChaptersJSON lists the chapters of NCTB's textbooks as their contents pages name them, with the first and last page
// of each in the PDF files of books.json.
//
//go:embed data/book_chapters.json
var bookChaptersJSON []byte

type bookChapter struct {
	// Bn or En is empty in a book that both versions share, such as Bangla or English.
	Bn string `json:"bn"`
	En string `json:"en"`
	// Was is the number the starter syllabus gave the same chapter, 0 for a chapter it did not have.
	Was int `json:"was"`
	// BnPages and EnPages are empty while that version's book was not looked at.
	BnPages []int `json:"bn_pages"`
	EnPages []int `json:"en_pages"`
}

// starterChapters are the chapter names each subject was first seeded with, in order.
func starterChapters() (map[string][]string, error) {
	var syllabus catalogFile
	if err := json.Unmarshal(catalogJSON, &syllabus); err != nil {
		return nil, fmt.Errorf("read catalog: %w", err)
	}
	var school struct {
		Chapters map[string][]string `json:"chapters"`
	}
	if err := json.Unmarshal(schoolJSON, &school); err != nil {
		return nil, fmt.Errorf("read school chapters: %w", err)
	}
	for _, s := range syllabus.Subjects {
		if len(s.Chapters) > 0 {
			school.Chapters[s.Slug] = s.Chapters
		}
	}

	return school.Chapters, nil
}

// BookChapters makes each subject's chapters follow its textbook, and sets the pages Read opens. The list changes once,
// and only while it is still the starter one; pages change only until staff set them.
func BookChapters(ctx context.Context) error {
	var subjects map[string][]bookChapter
	if err := json.Unmarshal(bookChaptersJSON, &subjects); err != nil {
		return fmt.Errorf("read book chapters: %w", err)
	}
	var files map[string]struct {
		Bn string `json:"bn"`
		En string `json:"en"`
	}
	if err := json.Unmarshal(booksJSON, &files); err != nil {
		return fmt.Errorf("read books: %w", err)
	}
	starter, err := starterChapters()
	if err != nil {
		return err
	}

	for slug, book := range subjects {
		subject, err := model.Query[models.Subject]().WhereEq("slug", slug).First(ctx)
		if err != nil {
			return fmt.Errorf("subject %s: %w", slug, err)
		}
		err = db.Transaction(ctx, func(ctx context.Context) error {
			if err := followBook(ctx, subject, starter[slug], book); err != nil {
				return err
			}
			// The pages belong to these files only, not to a book that staff chose.
			own := func(address *string, file string) bool { return address != nil && *address == file }

			return setBookPages(ctx, subject.ID, book, own(subject.BookBn, files[slug].Bn), own(subject.BookEn, files[slug].En))
		})
		if err != nil {
			return fmt.Errorf("chapters of %s: %w", slug, err)
		}
	}

	return nil
}

// followBook renames and renumbers a subject's starter chapters to the book's, and adds the ones that are missing. A
// starter chapter that the book does not have keeps its questions and comes after the book's.
func followBook(ctx context.Context, subject models.Subject, starter []string, book []bookChapter) error {
	chapters, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).OrderBy("number").Get(ctx)
	if err != nil || len(chapters) != len(starter) {
		return err
	}
	for i, c := range chapters {
		if c.AppNumber != nil || c.Number != i+1 || c.Name != starter[i] {
			return nil
		}
	}

	// The numbers are unique in a subject, so move them out of the way first.
	const away = 1000
	if _, err := db.Exec(ctx, "update chapters set app_number = number, number = number + ? where subject_id = ?", away, subject.ID); err != nil {
		return err
	}
	// An update writes only what differs from the model, so the models must hold the moved numbers.
	for i := range chapters {
		chapters[i].Number += away
	}
	bangla := len(starter) > 0 && bengali.MatchString(starter[0])
	for i, b := range book {
		names := db.Values{"name": b.En, "name_bn": b.Bn, "name_en": nil}
		switch {
		case b.Bn == "" || b.En == "":
			names = db.Values{"name": b.Bn + b.En, "name_bn": nil, "name_en": nil}
		case bangla:
			names = db.Values{"name": b.Bn, "name_bn": nil, "name_en": b.En}
		}
		if b.Was > 0 {
			names["number"] = i + 1
			if err := model.Update(ctx, &chapters[b.Was-1], names); err != nil {
				return err
			}
			continue
		}
		starter = append(starter, b.En)
		names["app_number"] = len(starter)
		if _, _, err := model.FirstOrCreate[models.Chapter](ctx, db.Values{"subject_id": subject.ID, "number": i + 1}, names); err != nil {
			return err
		}
	}
	next := len(book)
	for i := range chapters {
		if slices.ContainsFunc(book, func(b bookChapter) bool { return b.Was == i+1 }) {
			continue
		}
		next++
		if err := model.Update(ctx, &chapters[i], db.Values{"number": next}); err != nil {
			return err
		}
	}

	return nil
}

// setBookPages sets the pages of the chapters that still have the book's name, when bn or en says that the version's
// book is the file they were read from.
func setBookPages(ctx context.Context, subjectID int64, book []bookChapter, bn, en bool) error {
	chapters, err := model.Query[models.Chapter]().WhereEq("subject_id", subjectID).WhereNull("book_pages_at").Get(ctx)
	if err != nil {
		return err
	}
	for _, c := range chapters {
		i := slices.IndexFunc(book, func(b bookChapter) bool {
			return c.In(models.BanglaVersion).Name == b.Bn || c.In(models.EnglishVersion).Name == b.En
		})
		if i < 0 {
			continue
		}
		pages := db.Values{}
		if bn && len(book[i].BnPages) == 2 {
			pages["book_bn_from"], pages["book_bn_to"] = book[i].BnPages[0], book[i].BnPages[1]
		}
		if en && len(book[i].EnPages) == 2 {
			pages["book_en_from"], pages["book_en_to"] = book[i].EnPages[0], book[i].EnPages[1]
		}
		if len(pages) == 0 {
			continue
		}
		if err := model.Update(ctx, &c, pages); err != nil {
			return err
		}
	}

	return nil
}
