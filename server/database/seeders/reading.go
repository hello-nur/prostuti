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

// checkedReadings are the texts that open for students. The others are drafts that staff check and publish.
var checkedReadings = map[string]bool{"ssc_bio/1": true}

// factReadings is the subject whose drafts questions are written from, too. Any other chapter counts as the AI's until a
// person saves it, and no questions are written from it before that.
const factReadings = "ssc_bio"

// ChapterFile is the text of a chapter in the project's files, or "" when it has none in that version.
func ChapterFile(slug string, number int, version string) string {
	body, err := readingFiles.ReadFile(fmt.Sprintf("data/reading/%s/%d.%s.md", slug, number, version))
	if err != nil {
		return ""
	}

	return chapterText(body)
}

// chapterText is a file's text as it is kept, also when the file was saved on Windows.
func chapterText(body []byte) string {
	return strings.TrimSpace(strings.ReplaceAll(string(body), "\r\n", "\n"))
}

// Reading adds the textbook addresses and the chapter texts that are missing, and brings a chapter up to date with its file
// while no staff member has written in it. A published chapter stays published. It never changes what staff wrote.
func Reading(ctx context.Context) error {
	var books map[string]struct {
		Bn   string `json:"bn"`
		En   string `json:"en"`
		BnMB int    `json:"bn_mb"`
		EnMB int    `json:"en_mb"`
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
		// The sizes belong to these files only, not to an address that staff chose.
		_, err = db.Exec(ctx, `update subjects set
				book_bn_mb = case when book_bn = ? then ? else book_bn_mb end,
				book_en_mb = case when book_en = ? then ? else book_en_mb end
			where slug = ?`, b.Bn, b.BnMB, b.En, b.EnMB, slug)
		if err != nil {
			return fmt.Errorf("book size of %s: %w", slug, err)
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
		text := chapterText(body)
		sum := models.FileSum(text)
		reading, created, err := model.FirstOrCreate[models.ChapterReading](ctx,
			db.Values{"chapter_id": chapter.ID, "version": version},
			db.Values{"body": text, "published": checkedReadings[path.Join(slug, number)], "by_ai": slug != factReadings, "file_sum": sum})
		if err != nil || created || reading.Body != text && !reading.FollowsFile() {
			return err
		}

		return model.Update(ctx, &reading, db.Values{"body": text, "file_sum": sum})
	})
}
