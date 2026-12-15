// Package adminlevels lets content managers add and rename levels, such as Primary, Junior or BCS.
package adminlevels

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewLevel struct {
	Slug   string `json:"slug"`
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	Sort   int    `json:"sort"`
}

func (f *NewLevel) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Slug, rule.Required, rule.Max(30), rule.AlphaDash, rule.Unique("levels", "slug")),
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(100)),
		rule.Field(&f.Sort, rule.Between(0, 999)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewLevel]()
	if err != nil {
		return web.Fail(err)
	}

	level := models.Level{Slug: form.Slug, NameEn: form.NameEn, NameBn: form.NameBn, Sort: form.Sort}
	if err := model.Create(r, &level); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.level_added", "level", level.ID, map[string]any{"slug": level.Slug, "name": level.NameEn}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Level added.")

	return web.Back()
}

type Change struct {
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	Sort   int    `json:"sort"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(100)),
		rule.Field(&f.Sort, rule.Between(0, 999)),
	)
}

func Update(r *web.Request) *web.Response {
	level, err := model.FromRoute[models.Level](r, "level")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	before := map[string]any{"name_en": level.NameEn, "name_bn": level.NameBn, "sort": level.Sort}
	if err := model.Update(r, &level, db.Values{"name_en": form.NameEn, "name_bn": form.NameBn, "sort": form.Sort}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.level_changed", "level", level.ID, map[string]any{"from": before, "to": form}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Level saved.")

	return web.Back()
}
