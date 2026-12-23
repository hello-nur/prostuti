// Package adminsubjects lets content managers add and rename subjects.
package adminsubjects

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewSubject struct {
	Slug   string  `json:"slug"`
	NameEn string  `json:"name_en"`
	NameBn string  `json:"name_bn"`
	Icon   *string `json:"icon"`
	Sort   int     `json:"sort"`
	// Curriculum is optional so older forms keep working; it defaults to 2012.
	Curriculum string `json:"curriculum"`
	// OneVersion is for subjects both versions share as they are, such as English.
	OneVersion bool `json:"one_version"`
}

func (f *NewSubject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Slug, rule.Required, rule.Max(40), rule.Regex(`^[a-z0-9_]+$`), rule.Unique("subjects", "slug")),
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(100)),
		rule.Field(&f.Icon, rule.Max(16)),
		rule.Field(&f.Sort, rule.Between(0, 999)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewSubject]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Curriculum == "" {
		form.Curriculum = models.DefaultCurriculum
	}
	if ok, err := actions.AllowedCurriculum(r, form.Curriculum, models.DefaultCurriculum); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Invalid("curriculum", "Pick a curriculum listed in Settings.")
	}

	subject := models.Subject{Slug: form.Slug, NameEn: form.NameEn, NameBn: form.NameBn, Icon: form.Icon, Sort: form.Sort, Curriculum: form.Curriculum, OneVersion: form.OneVersion}
	if err := model.Create(r, &subject); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.subject_added", "subject", subject.ID, map[string]any{"slug": subject.Slug, "name": subject.NameEn, "curriculum": subject.Curriculum}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Subject added. Link it to a group so students see it.")

	return web.Back()
}

type Change struct {
	NameEn string  `json:"name_en"`
	NameBn string  `json:"name_bn"`
	Icon   *string `json:"icon"`
	Sort   int     `json:"sort"`
	// Curriculum left empty keeps the subject's current one.
	Curriculum string `json:"curriculum"`
	// OneVersion left out keeps the subject's current choice.
	OneVersion *bool `json:"one_version"`
	// BookBn and BookEn are the textbook's web addresses. Left out they stay; empty removes them.
	BookBn validation.Sometimes[*string] `json:"book_bn"`
	BookEn validation.Sometimes[*string] `json:"book_en"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BookBn, rule.Max(500), rule.Regex(`^https://`)),
		rule.Field(&f.BookEn, rule.Max(500), rule.Regex(`^https://`)),
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(100)),
		rule.Field(&f.Icon, rule.Max(16)),
		rule.Field(&f.Sort, rule.Between(0, 999)),
	)
}

func Update(r *web.Request) *web.Response {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Curriculum == "" {
		form.Curriculum = subject.Curriculum
	}
	if ok, err := actions.AllowedCurriculum(r, form.Curriculum, subject.Curriculum); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Invalid("curriculum", "Pick a curriculum listed in Settings.")
	}

	if form.OneVersion == nil {
		form.OneVersion = &subject.OneVersion
	}

	changes := db.Values{
		"name_en": form.NameEn, "name_bn": form.NameBn, "icon": form.Icon, "sort": form.Sort, "curriculum": form.Curriculum,
		"one_version": *form.OneVersion, "book_bn": form.BookBn, "book_en": form.BookEn,
	}
	before := map[string]any{"name_en": subject.NameEn, "name_bn": subject.NameBn, "curriculum": subject.Curriculum, "one_version": subject.OneVersion, "book_bn": subject.BookBn, "book_en": subject.BookEn}
	// A new address is another file, so the old size no longer holds, nor do the page numbers: showing them in another one would open the wrong chapter.
	// Our own copy is of the old file too.
	forget := db.Values{}
	old := []string{}
	if form.BookBn.Present && value(form.BookBn.Value) != value(subject.BookBn) {
		changes["book_bn_mb"] = nil
		forget["book_bn_from"], forget["book_bn_to"] = nil, nil
		old = append(old, subject.BookCopy(models.BanglaVersion))
	}
	if form.BookEn.Present && value(form.BookEn.Value) != value(subject.BookEn) {
		changes["book_en_mb"] = nil
		forget["book_en_from"], forget["book_en_to"] = nil, nil
		if !subject.OneBook() {
			old = append(old, subject.BookCopy(models.EnglishVersion))
		}
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if len(forget) > 0 {
			if _, err := db.Table("chapters").WhereEq("subject_id", subject.ID).Update(ctx, forget); err != nil {
				return err
			}
		}

		return model.Update(ctx, &subject, changes)
	})
	if err != nil {
		return web.Fail(err)
	}
	for _, path := range old {
		if err := storage.Delete(r, path); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.Audit(r, "syllabus.subject_changed", "subject", subject.ID, map[string]any{"from": before, "to": form}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Subject saved.")

	return web.Back()
}

func value(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
