// Package adminreading lets content managers write the chapters students read, and shows which are still missing.
package adminreading

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// MaxBody is the longest text of a chapter, in letters.
const MaxBody = 200_000

type row struct {
	ID        int64  `db:"id" json:"id"`
	SubjectID int64  `db:"subject_id" json:"subject_id"`
	Number    int    `db:"number" json:"number"`
	Name      string `db:"name" json:"name"`
	// Bn and En are "published", "draft" or "" when the version has no text.
	Bn string `db:"bn" json:"bn"`
	En string `db:"en" json:"en"`
	// BnPages and EnPages tell whether the chapter's pages in that textbook are set.
	BnPages bool `db:"bn_pages" json:"bn_pages"`
	EnPages bool `db:"en_pages" json:"en_pages"`
}

// Index lists every chapter with the state of its textbook pages and its text in both versions.
func Index(r *web.Request) *web.Response {
	subjects, err := model.Query[models.Subject]().
		WhereRaw("exists (select 1 from chapters c where c.subject_id = subjects.id)").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[row](r, `select c.id, c.subject_id, c.number, c.name,
			coalesce(max(case when t.version = 'bn' then case when t.published then 'published' else 'draft' end end), '') as bn,
			coalesce(max(case when t.version = 'en' then case when t.published then 'published' else 'draft' end end), '') as en,
			c.book_bn_from is not null as bn_pages, c.book_en_from is not null as en_pages
		from chapters c left join chapter_readings t on t.chapter_id = c.id
		group by c.id order by c.subject_id, c.number`)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Reading/Index", inertia.Props{"subjects": subjects, "chapters": rows})
}

func Edit(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().With("subject").FromRoute(r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	texts, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapter.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Reading/Edit", inertia.Props{"chapter": chapter, "texts": texts, "max": MaxBody})
}

type Form struct {
	Version   string `json:"version"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required, rule.In(models.StudyVersions...)),
		rule.Field(&f.Body, rule.Max(MaxBody)),
	)
}

// Update saves one version of a chapter's text. An empty text removes that version.
func Update(r *web.Request) *web.Response {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Body = strings.TrimSpace(form.Body)
	user := models.CurrentUser(r)

	if form.Body == "" {
		if _, err := db.Table("chapter_readings").WhereEq("chapter_id", chapter.ID).WhereEq("version", form.Version).Delete(r); err != nil {
			return web.Fail(err)
		}
	} else {
		text, created, err := model.FirstOrCreate[models.ChapterReading](r,
			db.Values{"chapter_id": chapter.ID, "version": form.Version},
			db.Values{"body": form.Body, "published": form.Published, "updated_by": user.ID})
		if err != nil {
			return web.Fail(err)
		}
		if !created {
			if err := model.Update(r, &text, db.Values{"body": form.Body, "published": form.Published, "updated_by": user.ID}); err != nil {
				return web.Fail(err)
			}
		}
	}
	if err := actions.Audit(r, "syllabus.reading_updated", "chapter", chapter.ID, map[string]any{
		"version": form.Version, "published": form.Published && form.Body != "", "characters": len([]rune(form.Body)),
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Chapter text saved.")

	return web.Back()
}
