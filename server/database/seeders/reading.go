package seeders

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// booksJSON holds the addresses of NCTB's official textbooks for 2026, as nctb.gov.bd lists them.
//
//go:embed data/books.json
var booksJSON []byte

// readingFiles are the chapters written for the reader, as subject/chapter.version.md.
//
//go:embed data/reading
var readingFiles embed.FS

// Reading adds the textbook addresses and the chapter texts that are missing. It never changes one that is there.
func Reading(ctx context.Context) error {
	var books map[string]struct {
		Bn string `json:"bn"`
		En string `json:"en"`
	}
	if err := json.Unmarshal(booksJSON, &books); err != nil {
		return fmt.Errorf("read books: %w", err)
	}
	for slug, b := range books {
		_, err := db.Table("subjects").WhereEq("slug", slug).WhereNull("book_bn").WhereNull("book_en").
			Update(ctx, db.Values{"book_bn": b.Bn, "book_en": b.En})
		if err != nil {
			return fmt.Errorf("book of %s: %w", slug, err)
		}
	}

	return fs.WalkDir(readingFiles, "data/reading", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		number, version, ok := strings.Cut(strings.TrimSuffix(path.Base(file), ".md"), ".")
		n, bad := strconv.Atoi(number)
		if !ok || bad != nil {
			return fmt.Errorf("%s is not named chapter.version.md", file)
		}
		body, err := readingFiles.ReadFile(file)
		if err != nil {
			return err
		}
		slug := path.Base(path.Dir(file))
		chapter, err := model.Query[models.Chapter]().
			WhereRaw("subject_id = (select id from subjects where slug = ?)", slug).WhereEq("number", n).First(ctx)
		if err != nil {
			return fmt.Errorf("chapter %s %d: %w", slug, n, err)
		}
		_, _, err = model.FirstOrCreate[models.ChapterReading](ctx,
			db.Values{"chapter_id": chapter.ID, "version": version},
			db.Values{"body": strings.TrimSpace(string(body)), "published": true})

		return err
	})
}
