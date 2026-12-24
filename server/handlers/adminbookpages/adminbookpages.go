// Package adminbookpages lets content managers say where each chapter is in the subject's textbook, which is what Read
// opens.
package adminbookpages

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

// MaxPage is the highest page number a book may have.
const MaxPage = 3000

type pages struct {
	ID     int64 `json:"id"`
	BnFrom *int  `json:"bn_from"`
	BnTo   *int  `json:"bn_to"`
	EnFrom *int  `json:"en_from"`
	EnTo   *int  `json:"en_to"`
}

type row struct {
	pages
	Number int        `json:"number"`
	Name   string     `json:"name"`
	SetAt  *time.Time `json:"set_at"`
}

func Edit(r *web.Request) *web.Response {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).OrderBy("number").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	books, err := catalog.Books(r, subject, models.BanglaVersion)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]row, len(chapters))
	for i, c := range chapters {
		rows[i] = row{pages{c.ID, c.BookBnFrom, c.BookBnTo, c.BookEnFrom, c.BookEnTo}, c.Number, c.BothNames(models.EnglishVersion), c.BookPagesAt}
	}

	return inertia.Render("Admin/Reading/Pages", inertia.Props{
		"subject": subject, "books": books, "chapters": rows, "max": MaxPage,
	})
}

type Form struct {
	Chapters []pages `json:"chapters"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Chapters, rule.Required, rule.Max(200)))
}

// wrong is what to correct in a chapter's first and last page, or "".
func wrong(from, to *int) string {
	switch {
	case from == nil && to == nil:
		return ""
	case from == nil || to == nil:
		return "needs both a first and a last page, or neither"
	case *from < 1 || *to > MaxPage:
		return fmt.Sprintf("needs pages from 1 to %d", MaxPage)
	case *from > *to:
		return "ends before it starts"
	}

	return ""
}

// Update saves the pages of a subject's chapters together. Chapters whose pages did not change keep following the
// starter list.
func Update(r *web.Request) *web.Response {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	known := map[int64]models.Chapter{}
	for _, c := range chapters {
		known[c.ID] = c
	}
	for _, p := range form.Chapters {
		c, ok := known[p.ID]
		if !ok {
			return web.Invalid("chapters", "A chapter of this list is not in the subject. Reload the page and try again.")
		}
		if problem := wrong(p.BnFrom, p.BnTo); problem != "" {
			return web.Invalid("chapters", fmt.Sprintf("Chapter %d %s in the Bangla book.", c.Number, problem))
		}
		if problem := wrong(p.EnFrom, p.EnTo); problem != "" {
			return web.Invalid("chapters", fmt.Sprintf("Chapter %d %s in the English book.", c.Number, problem))
		}
	}

	changed := []int{}
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, p := range form.Chapters {
			c := known[p.ID]
			if same(p.BnFrom, c.BookBnFrom) && same(p.BnTo, c.BookBnTo) && same(p.EnFrom, c.BookEnFrom) && same(p.EnTo, c.BookEnTo) {
				continue
			}
			if err := model.Update(ctx, &c, db.Values{
				"book_bn_from": p.BnFrom, "book_bn_to": p.BnTo, "book_en_from": p.EnFrom, "book_en_to": p.EnTo, "book_pages_at": date.Now(ctx),
			}); err != nil {
				return err
			}
			// What the AI noted down came from the old pages.
			if _, err := db.Table("chapter_notes").WhereEq("chapter_id", c.ID).Delete(ctx); err != nil {
				return err
			}
			changed = append(changed, c.Number)
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if len(changed) > 0 {
		if err := actions.Audit(r, "syllabus.book_pages_updated", "subject", subject.ID, map[string]any{"chapters": changed}); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Chapter pages saved.")

	return web.Back()
}

func same(a, b *int) bool {
	return a == b || a != nil && b != nil && *a == *b
}
