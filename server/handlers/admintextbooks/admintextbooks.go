// Package admintextbooks lets content managers keep our own copies of the NCTB textbooks, so that reading does not depend
// on Google Drive. A copy is used as soon as its file is in the books folder, however it came there.
package admintextbooks

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/jobs"
	"app/models"
)

// MaxMB is the largest textbook file that can be uploaded, in megabytes.
const MaxMB = 300

type row struct {
	models.Book
	SubjectID int64  `json:"subject_id"`
	NameEn    string `json:"name_en"`
	NameBn    string `json:"name_bn"`
	Slug      string `json:"slug"`
	// Shared tells that both versions use this file.
	Shared bool `json:"shared"`
	// File is the name the copy must have.
	File string `json:"file"`
	// Chapters is how many chapters open from this book.
	Chapters int `json:"chapters"`
	// Size is the copy's size in bytes, 0 without a copy.
	Size     int64      `json:"size"`
	CopiedAt *time.Time `json:"copied_at"`
	// CutError is why the copy could not be cut into single pages, or "".
	CutError string `json:"cut_error"`
}

type paged struct {
	SubjectID int64 `db:"subject_id"`
	Bn        int   `db:"bn"`
	En        int   `db:"en"`
}

// Index lists every textbook file of the site and which of them we keep.
func Index(r *web.Request) *web.Response {
	subjects, err := model.Query[models.Subject]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := db.Select[paged](r, `select subject_id, count(book_bn_from) as bn, count(book_en_from) as en from chapters group by subject_id`)
	if err != nil {
		return web.Fail(err)
	}
	chapters := map[int64]paged{}
	for _, c := range counts {
		chapters[c.SubjectID] = c
	}

	rows := []row{}
	for _, s := range subjects {
		for _, b := range s.Books(models.BanglaVersion) {
			line := row{Book: b, SubjectID: s.ID, NameEn: s.NameEn, NameBn: s.NameBn, Slug: s.Slug, Shared: s.OneBook(), File: s.BookFile(b.Version), Chapters: chapters[s.ID].Bn}
			if b.Version == models.EnglishVersion {
				line.Chapters = chapters[s.ID].En
			}
			file, err := storage.Stat(r, s.BookCopy(b.Version))
			if err == nil {
				line.Size, line.CopiedAt = file.Size, &file.LastModified
				if err := cutInto(r, s, &line); err != nil {
					return web.Fail(err)
				}
			} else if !errors.Is(err, fs.ErrNotExist) {
				return web.Fail(err)
			}
			rows = append(rows, line)
		}
	}

	problem, err := jobs.CutProblem(r)
	if err != nil {
		return web.Fail(err)
	}
	cutting, err := jobs.CuttingNow(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Reading/Textbooks", inertia.Props{"books": rows, "maxMB": MaxMB, "cutProblem": problem, "cutting": cutting})
}

// cutInto fills in how cutting the copy into single pages went.
func cutInto(ctx context.Context, subject models.Subject, line *row) error {
	copy, err := catalog.BookCopy(ctx, subject, line.Version)
	if err != nil {
		return err
	}
	cut, err := catalog.BookCut(ctx, subject, line.Version, copy)
	if err != nil || cut == nil {
		return err
	}
	line.Cut, line.CutError = cut.Pages, cut.Error

	return nil
}

type Form struct {
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Mimes("pdf"), rule.Max(MaxMB*1024)))
}

// Store keeps an uploaded PDF as our copy of one textbook.
func Store(r *web.Request) *web.Response {
	subject, version, err := book(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := form.File.StoreAs(r, storage.From(r), models.BooksFolder, subject.BookFile(version)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.textbook_copied", "subject", subject.ID, map[string]any{"file": subject.BookFile(version)}); err != nil {
		return web.Fail(err)
	}
	if err := jobs.QueueCutBooks(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Textbook saved on this server.")

	return web.Back()
}

// Destroy removes our copy, so the book opens from Google Drive again.
func Destroy(r *web.Request) *web.Response {
	subject, version, err := book(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := catalog.ForgetCopy(r, subject.BookFile(version)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.textbook_copy_removed", "subject", subject.ID, map[string]any{"file": subject.BookFile(version)}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Copy removed. The book opens from Google Drive again.")

	return web.Back()
}

// book is the subject and version in the address, when the subject has that textbook.
func book(r *web.Request) (models.Subject, string, error) {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return subject, "", err
	}
	version := r.PathValue("version")
	for _, b := range subject.Books(version) {
		if b.Version == version {
			return subject, version, nil
		}
	}

	return subject, "", web.Errorf(http.StatusNotFound, "This subject has no such textbook.")
}
