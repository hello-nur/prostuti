// Package resultrolls reads the roll numbers of a result from its PDF, or from text an exam manager pastes when the
// PDF is a scan.
package resultrolls

import (
	"fmt"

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

type Upload struct {
	PDF   *web.Upload `json:"pdf"`
	Rolls string      `json:"rolls"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PDF, rule.When(f.Rolls == "", rule.Required), rule.Mimes("pdf"), rule.Max(20480)),
		rule.Field(&f.Rolls, rule.Max(2_000_000)),
	)
}

func Store(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.ResultSource](r, "result")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	text := form.Rolls
	if form.PDF != nil {
		file, err := form.PDF.Open()
		if err != nil {
			return web.Fail(err)
		}
		defer file.Close()

		text, err = actions.PDFText(file, form.PDF.Size)
		if err != nil {
			return web.Invalid("pdf", err.Error()+". Paste the roll numbers instead.")
		}

		path, err := form.PDF.Store(r, storage.Use("public"), "results")
		if err != nil {
			return web.Fail(err)
		}
		old := source.PDFPath
		if err := model.Update(r, &source, db.Values{"pdf_path": path}); err != nil {
			return web.Fail(err)
		}
		if old != nil {
			_ = storage.Use("public").Delete(r, *old)
		}
	}

	rolls := actions.Rolls(text)
	if len(rolls) == 0 {
		if form.PDF != nil {
			return web.Invalid("pdf", "No roll numbers were found in this PDF. It may be a scan: paste the rolls instead.")
		}
		return web.Invalid("rolls", "No roll numbers were found in this text.")
	}
	if err := actions.SetRolls(r, &source, rolls); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "result.rolls_read", "result_source", source.ID, map[string]any{"rolls": len(rolls)}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Read %d roll numbers. Check the sample below before publishing.", len(rolls)))

	return web.Back()
}
