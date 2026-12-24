package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"go.laravel.com/storage"

	"app/books"
	"app/models"
)

// Books are the subject's textbooks, the given version's first, each with what we know of our own copy.
func Books(ctx context.Context, subject models.Subject, version string) ([]models.Book, error) {
	list := subject.Books(version)
	for i := range list {
		if err := FindCopy(ctx, subject, &list[i]); err != nil {
			return nil, err
		}
	}

	return list, nil
}

// FindCopy fills in the name of our own copy of the book, and how many pages it was cut into.
func FindCopy(ctx context.Context, subject models.Subject, book *models.Book) error {
	var err error
	if book.Copy, err = BookCopy(ctx, subject, book.Version); err != nil || book.Copy == "" {
		return err
	}
	cut, err := BookCut(ctx, subject, book.Version, book.Copy)
	if err != nil {
		return err
	}
	if cut != nil {
		book.Cut = cut.Pages
	}

	return nil
}

// BookCopy names our own copy of the version's textbook, or "" when we keep none.
func BookCopy(ctx context.Context, subject models.Subject, version string) (string, error) {
	file, err := storage.Stat(ctx, subject.BookCopy(version))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x-%x", file.Size, file.LastModified.Unix()), nil
}

// Cut tells how cutting a copy into single pages ended.
type Cut struct {
	// Pages is 0 when it failed.
	Pages int    `json:"pages"`
	Error string `json:"error,omitempty"`
}

// BookCut tells how cutting the copy into single pages ended, or nil while it did not happen yet.
func BookCut(ctx context.Context, subject models.Subject, version, copy string) (*Cut, error) {
	cut, err := storage.JSON[Cut](ctx, cutFile(subject, version, copy))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &cut, nil
}

// pagesFolder is where the single pages of a copy are kept, named after its file. It is not inside the folder of the
// books, which belongs to someone else when staff made it by hand.
func pagesFolder(file string) string {
	return "book-pages/" + strings.TrimSuffix(file, ".pdf")
}

func cutFile(subject models.Subject, version, copy string) string {
	return pagesFolder(subject.BookFile(version)) + "/" + copy + ".json"
}

// BookPage is where one page of the copy is kept.
func BookPage(subject models.Subject, version, copy string, page int) string {
	return fmt.Sprintf("%s/%s/%d.pdf", pagesFolder(subject.BookFile(version)), copy, page)
}

// CutBook cuts our copy of the version's textbook into single pages, in place of the pages of an older copy. A file that
// cannot be cut is noted, so that it is not tried again until it is replaced; the whole copy still opens.
func CutBook(ctx context.Context, subject models.Subject, version, copy string) error {
	folder := pagesFolder(subject.BookFile(version))
	// Making the folder first finds out that the server may not write there before the whole book is read.
	if err := errors.Join(storage.DeleteDirectory(ctx, folder), storage.MakeDirectory(ctx, folder)); err != nil {
		return err
	}
	file, err := storage.ReadStream(ctx, subject.BookCopy(version))
	if err != nil {
		return err
	}
	defer file.Close()

	var full error
	pages, err := books.Pages(ctx, file, func(page int, pdf []byte) error {
		full = storage.Put(ctx, BookPage(subject, version, copy, page), pdf)
		return full
	})
	if full != nil || ctx.Err() != nil {
		return errors.Join(full, ctx.Err())
	}
	cut := Cut{Pages: pages}
	if err != nil {
		if err := storage.DeleteDirectory(ctx, folder); err != nil {
			return err
		}
		cut.Error = err.Error()
	}
	note, err := json.Marshal(cut)
	if err != nil {
		return err
	}

	return storage.Put(ctx, cutFile(subject, version, copy), note)
}

// ForgetCopy removes our own copy of a textbook, given the name of its file, and its single pages.
func ForgetCopy(ctx context.Context, file string) error {
	if err := storage.Delete(ctx, models.BooksFolder+"/"+file); err != nil {
		return err
	}

	return storage.DeleteDirectory(ctx, pagesFolder(file))
}
