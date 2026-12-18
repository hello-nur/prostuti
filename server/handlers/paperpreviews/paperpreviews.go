// Package paperpreviews reads a pasted or uploaded past paper into questions the reviewer checks before saving.
package paperpreviews

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Paper struct {
	ChapterID int64       `json:"chapter_id"`
	Text      string      `json:"text"`
	PDF       *web.Upload `json:"pdf"`
}

func (f *Paper) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.Text, rule.When(f.PDF == nil, rule.Required), rule.Max(500_000)),
		rule.Field(&f.PDF, rule.Mimes("pdf"), rule.Max(20480)),
	)
}

// PreviewItem is a parsed question with the chapter's questions that read like it.
type PreviewItem struct {
	actions.PaperQuestion
	Duplicates []actions.Duplicate `json:"duplicates"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Paper]()
	if err != nil {
		return web.Fail(err)
	}

	text := form.Text
	if form.PDF != nil {
		file, err := form.PDF.Open()
		if err != nil {
			return web.Fail(err)
		}
		defer file.Close()
		if text, err = actions.PDFText(file, form.PDF.Size); err != nil || strings.TrimSpace(text) == "" {
			return web.Invalid("pdf", "No text could be read from this PDF. It may be a scan: copy the text and paste it instead.")
		}
	}

	parsed := actions.ParsePaper(text)
	if len(parsed) == 0 {
		field := "text"
		if form.PDF != nil {
			field = "pdf"
		}
		return web.Invalid(field, "No numbered questions were found. Each question should start with its number, such as 1. or ১।")
	}

	items := make([]PreviewItem, len(parsed))
	for i, q := range parsed {
		dupes, err := actions.Duplicates(r, form.ChapterID, q.Stem, 0)
		if err != nil {
			return web.Fail(err)
		}
		items[i] = PreviewItem{PaperQuestion: q, Duplicates: dupes}
	}
	inertia.Flash(r, "paper", items)

	return web.Back()
}
