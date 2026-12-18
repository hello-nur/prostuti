// Package adminchaptersheets lets content managers write a chapter's one-page formula and summary sheet.
package adminchaptersheets

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/sheets"
	"app/models"
)

// MaxSheet is the longest sheet; more would shrink too small to read on one page.
const MaxSheet = 4000

func Edit(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().With("subject").FromRoute(r, "chapter")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Sheet", inertia.Props{
		"chapter": chapter,
		"sheet":   chapter.Sheet,
		"pdf":     sheets.URL(chapter.ID),
		"max":     MaxSheet,
	})
}

type Form struct {
	Sheet string `json:"sheet"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Sheet, rule.Max(MaxSheet)))
}

func Update(r *web.Request) *web.Response {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	// An empty sheet clears the date too, so lists can tell from the date alone that a chapter has a sheet.
	var stamp any
	if form.Sheet = strings.TrimSpace(form.Sheet); form.Sheet != "" {
		stamp = date.Now(r)
	}
	if err := model.Update(r, &chapter, db.Values{"sheet": form.Sheet, "sheet_updated_at": stamp}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.sheet_updated", "chapter", chapter.ID, map[string]any{"characters": len([]rune(form.Sheet))}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Sheet saved.")

	return web.Back()
}
