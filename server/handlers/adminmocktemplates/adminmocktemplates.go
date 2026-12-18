// Package adminmocktemplates lets content managers keep ready-made mock tests that match real papers' subject weights.
package adminmocktemplates

import (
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

func Index(r *web.Request) *web.Response {
	templates, err := model.Query[models.MockTemplate]().With("track").OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := catalog.AllTracks(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := model.Query[models.Subject]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	links, err := db.Select[struct {
		TrackID   int64 `json:"track_id" db:"track_id"`
		SubjectID int64 `json:"subject_id" db:"subject_id"`
	}](r, "select track_id, subject_id from subject_track order by sort")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/MockTemplates", inertia.Props{
		"templates": templates,
		"tracks":    tracks,
		"subjects":  subjects,
		"links":     links,
	})
}

type Form struct {
	TrackID         int64                 `json:"track_id"`
	NameEn          string                `json:"name_en"`
	NameBn          string                `json:"name_bn"`
	DurationMinutes int                   `json:"duration_minutes"`
	NegativeMark    float64               `json:"negative_mark"`
	Distribution    []models.TemplatePart `json:"distribution"`
	Active          bool                  `json:"active"`
	Sort            int                   `json:"sort"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TrackID, rule.When(f.TrackID != 0, model.Exists[models.Track]())),
		rule.Field(&f.NameEn, rule.Required, rule.Max(150)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(150)),
		rule.Field(&f.DurationMinutes, rule.Required, rule.Between(5, 300)),
		rule.Field(&f.NegativeMark, rule.Between(0, 1)),
		rule.Field(&f.Distribution, rule.Required, rule.Max(20)),
		rule.Field(&f.Sort, rule.Between(0, 999)),
	)
}

// parts drops empty rows and checks every subject exists and the paper has a sensible size.
func (f *Form) parts(r *web.Request) ([]models.TemplatePart, *web.Response) {
	parts := []models.TemplatePart{}
	total := 0
	for _, p := range f.Distribution {
		if p.Count <= 0 || p.SubjectID == 0 {
			continue
		}
		if p.Count > 200 {
			return nil, web.Invalid("distribution", "A subject can have at most 200 questions.")
		}
		parts = append(parts, p)
		total += p.Count
	}
	if len(parts) == 0 {
		return nil, web.Invalid("distribution", "Give at least one subject some questions.")
	}
	if total > 300 {
		return nil, web.Invalid("distribution", "A mock test can have at most 300 questions.")
	}
	ids := make([]int64, len(parts))
	for i, p := range parts {
		ids[i] = p.SubjectID
	}
	found, err := model.Query[models.Subject]().WhereIn("id", ids).Count(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	if found != len(parts) {
		return nil, web.Invalid("distribution", "Each subject must be listed once and exist.")
	}

	return parts, nil
}

func (f *Form) values(parts []models.TemplatePart) db.Values {
	values := db.Values{
		"track_id": nil, "name_en": f.NameEn, "name_bn": f.NameBn, "duration_minutes": f.DurationMinutes,
		"negative_mark": f.NegativeMark, "distribution": db.JSON[[]models.TemplatePart]{V: parts}, "active": f.Active, "sort": f.Sort,
	}
	if f.TrackID != 0 {
		values["track_id"] = f.TrackID
	}

	return values
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	parts, invalid := form.parts(r)
	if invalid != nil {
		return invalid
	}

	template := models.MockTemplate{
		NameEn: form.NameEn, NameBn: form.NameBn, DurationMinutes: form.DurationMinutes, NegativeMark: form.NegativeMark,
		Distribution: db.JSON[[]models.TemplatePart]{V: parts}, Active: form.Active, Sort: form.Sort,
	}
	if form.TrackID != 0 {
		template.TrackID = &form.TrackID
	}
	if err := model.Create(r, &template); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "mock_template.created", "mock_template", template.ID, map[string]any{"name": template.NameEn, "total": template.Total()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Mock template saved.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	template, err := model.FromRoute[models.MockTemplate](r, "mock_template")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	parts, invalid := form.parts(r)
	if invalid != nil {
		return invalid
	}

	before := snapshot(&template)
	if err := model.Update(r, &template, form.values(parts)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "mock_template.updated", "mock_template", template.ID, map[string]any{"from": before, "to": snapshot(&template)}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Mock template saved. New mock tests use it; tests already started keep their questions.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	template, err := model.FromRoute[models.MockTemplate](r, "mock_template")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &template); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "mock_template.deleted", "mock_template", template.ID, map[string]any{"name": template.NameEn}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Mock template deleted.")

	return web.Back()
}

func snapshot(t *models.MockTemplate) map[string]any {
	return map[string]any{
		"name_en": t.NameEn, "track_id": t.TrackID, "duration_minutes": t.DurationMinutes, "negative_mark": t.NegativeMark,
		"distribution": t.Distribution.V, "active": t.Active,
	}
}
