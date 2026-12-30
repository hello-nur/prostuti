// Package adminreading lets content managers write the chapters students read, and shows which are still missing.
package adminreading

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/database/seeders"
	"app/models"
	"app/services"
)

// MaxBody is the longest text of a chapter, in letters.
const MaxBody = 200_000

type row struct {
	ID        int64  `db:"id" json:"id"`
	SubjectID int64  `db:"subject_id" json:"subject_id"`
	Number    int    `db:"number" json:"number"`
	Name      string `db:"name" json:"name"`
	// Bn and En are "published", "draft", "ai" for a draft of the AI that nobody checked, or "" when the version has no text.
	Bn string `db:"bn" json:"bn"`
	En string `db:"en" json:"en"`
	// BnPages and EnPages tell whether the chapter's pages in that textbook are set.
	BnPages bool `db:"bn_pages" json:"bn_pages"`
	EnPages bool `db:"en_pages" json:"en_pages"`
	// CanDraft is whether the AI can write the chapter's lessons: it has no text yet and its pages are known.
	CanDraft bool `db:"-" json:"can_draft"`
	// Writing is how far the AI is with the lessons, "" when nobody asked for them, and Problem why it failed.
	Writing string `db:"writing" json:"writing"`
	Problem string `db:"problem" json:"problem"`
}

// Index lists every chapter with the state of its textbook pages and its text in both versions.
func Index(r *web.Request) *web.Response {
	subjects, err := model.Query[models.Subject]().
		WhereRaw("exists (select 1 from chapters c where c.subject_id = subjects.id)").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[row](r, `select c.id, c.subject_id, c.number, c.name,
			coalesce(max(case when t.version = 'bn' then case when t.published then 'published' when t.by_ai then 'ai' else 'draft' end end), '') as bn,
			coalesce(max(case when t.version = 'en' then case when t.published then 'published' when t.by_ai then 'ai' else 'draft' end end), '') as en,
			c.book_bn_from is not null as bn_pages, c.book_en_from is not null as en_pages,
			coalesce(d.status, '') as writing, coalesce(d.error, '') as problem
		from chapters c left join chapter_readings t on t.chapter_id = c.id left join lesson_drafts d on d.chapter_id = c.id
		group by c.id, d.id order by c.subject_id, c.number`)
	if err != nil {
		return web.Fail(err)
	}

	drafts, err := draftable(r, subjects)
	if err != nil {
		return web.Fail(err)
	}
	for i, c := range rows {
		rows[i].CanDraft = drafts[c.ID] && c.Bn == "" && c.En == ""
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Reading/Index", inertia.Props{"subjects": subjects, "chapters": rows, "canRead": client.ReadsBooks()})
}

// draftable are the chapters whose pages the AI can read.
func draftable(ctx context.Context, subjects []models.Subject) (map[int64]bool, error) {
	chapters, err := model.Query[models.Chapter]().WhereRaw("coalesce(book_bn_from, book_en_from) is not null").Get(ctx)
	if err != nil {
		return nil, err
	}
	bySubject := map[int64]models.Subject{}
	for _, s := range subjects {
		bySubject[s.ID] = s
	}
	can := map[int64]bool{}
	for _, c := range chapters {
		can[c.ID] = c.QuestionPages(bySubject[c.SubjectID]) != nil
	}

	return can, nil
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

	files := map[string]string{}
	for _, version := range models.StudyVersions {
		files[version] = seeders.ChapterFile(chapter.Subject.Slug, chapter.Number, version)
	}

	return inertia.Render("Admin/Reading/Edit", inertia.Props{"chapter": chapter, "texts": texts, "files": files, "max": MaxBody})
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
	chapter, err := model.Query[models.Chapter]().With("subject").FromRoute(r, "chapter")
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
		values := db.Values{"body": form.Body, "published": form.Published, "updated_by": user.ID, "by_ai": false}
		if form.Body == seeders.ChapterFile(chapter.Subject.Slug, chapter.Number, form.Version) {
			values["file_sum"] = models.FileSum(form.Body)
		}
		text, created, err := model.FirstOrCreate[models.ChapterReading](r, db.Values{"chapter_id": chapter.ID, "version": form.Version}, values)
		if err != nil {
			return web.Fail(err)
		}
		if !created {
			if err := model.Update(r, &text, values); err != nil {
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
