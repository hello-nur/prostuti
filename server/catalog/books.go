package catalog

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"go.laravel.com/storage"

	"app/models"
)

// Books are the subject's textbooks, the given version's first, each with the name of our own copy when we keep one.
func Books(ctx context.Context, subject models.Subject, version string) ([]models.Book, error) {
	books := subject.Books(version)
	for i, b := range books {
		var err error
		if books[i].Copy, err = BookCopy(ctx, subject, b.Version); err != nil {
			return nil, err
		}
	}

	return books, nil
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
