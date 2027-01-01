// Package adminjobcategories lets staff keep the categories that students filter job circulars by. They are shown on the
// admin's Circulars page.
package adminjobcategories

import (
	"fmt"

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
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	// Track is the slug of the group that prepares for these jobs, empty for none.
	Track string `json:"track"`
	Sort  int    `json:"sort"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(150)),
		rule.Field(&f.Track, rule.When(f.Track != "", model.Exists[models.Track]("slug"))),
		rule.Field(&f.Sort, rule.Between(0, 9999)),
	)
}

func (f *Form) values() db.Values {
	var track *string
	if f.Track != "" {
		track = &f.Track
	}

	return db.Values{"name_en": f.NameEn, "name_bn": f.NameBn, "track": track, "sort": f.Sort}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	// The address is made once and kept, so a renamed category keeps its links.
	base := actions.Slugify(form.NameEn, 50)
	slug := base
	for n := 2; ; n++ {
		taken, err := model.Query[models.JobCategory]().WhereEq("slug", slug).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !taken {
			break
		}
		slug = fmt.Sprintf("%s-%d", base, n)
	}
	category, _, err := model.FirstOrCreate[models.JobCategory](r, db.Values{"slug": slug}, form.values())
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "job_category.created", "job_category", category.ID, map[string]any{"name": category.NameEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Category added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.JobCategory](r, "job_category")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	before := category
	if err := model.Update(r, &category, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "job_category.updated", "job_category", category.ID, map[string]any{
		"from": map[string]any{"name": before.NameEn, "name_bn": before.NameBn, "track": before.Track, "sort": before.Sort},
		"to":   map[string]any{"name": category.NameEn, "name_bn": category.NameBn, "track": category.Track, "sort": category.Sort},
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Category saved.")

	return web.Back()
}

// Destroy removes a category. Its circulars stay, without one.
func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.JobCategory](r, "job_category")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "job_category.deleted", "job_category", category.ID, map[string]any{"name": category.NameEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Category removed.")

	return web.Back()
}
