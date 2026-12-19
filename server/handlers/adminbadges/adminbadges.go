// Package adminbadges keeps the badges quests award. A badge is awarded to a student once, however often its quest is done.
package adminbadges

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	NameEn        string `json:"name_en"`
	NameBn        string `json:"name_bn"`
	DescriptionEn string `json:"description_en"`
	DescriptionBn string `json:"description_bn"`
	Icon          string `json:"icon"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(80)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(120)),
		rule.Field(&f.DescriptionEn, rule.Max(300)),
		rule.Field(&f.DescriptionBn, rule.Max(400)),
		rule.Field(&f.Icon, rule.Required, rule.Max(16)),
	)
}

func (f *Form) values() db.Values {
	text := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	return db.Values{"name_en": f.NameEn, "name_bn": f.NameBn, "description_en": text(f.DescriptionEn),
		"description_bn": text(f.DescriptionBn), "icon": f.Icon}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	v := form.values()
	v["created_at"], v["updated_at"] = date.Now(r), date.Now(r)
	newID, err := db.Table("badges").InsertGetID(r, v)
	if err != nil {
		return web.Fail(err)
	}
	badge := models.Badge{ID: newID}
	if err := actions.Audit(r, "badge.created", "badge", badge.ID, map[string]any{"name": form.NameEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Badge created.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	badge, err := model.FromRoute[models.Badge](r, "badge")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	before := badge.NameEn
	if err := model.Update(r, &badge, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "badge.updated", "badge", badge.ID, map[string]any{"from": before, "to": badge.NameEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Badge saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	badge, err := model.FromRoute[models.Badge](r, "badge")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &badge); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "badge.deleted", "badge", badge.ID, map[string]any{"name": badge.NameEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Badge deleted. Students who earned it no longer see it.")

	return web.Back()
}
