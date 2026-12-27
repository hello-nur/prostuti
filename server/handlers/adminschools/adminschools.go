// Package adminschools keeps the list of schools students pick from.
package adminschools

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profile"
	"app/models"
)

type Filters struct {
	Q        string `json:"q"`
	District string `json:"district"`
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.School]().WithCount("students").OrderBy("district").OrderBy("name_en")
	if f.Q != "" {
		like := "%" + f.Q + "%"
		query = query.WhereRaw("(name_en ilike ? or name_bn ilike ? or eiin = ?)", like, like, f.Q)
	}
	if f.District != "" {
		query = query.WhereEq("district", f.District)
	}
	page, err := query.Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Schools", inertia.Props{
		"schools": page.WithQueryString(), "filters": f, "districts": profile.Districts, "types": models.SchoolTypes,
	})
}

type Form struct {
	NameEn   string `json:"name_en"`
	NameBn   string `json:"name_bn"`
	EIIN     string `json:"eiin"`
	Type     string `json:"type"`
	District string `json:"district"`
	Upazila  string `json:"upazila"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(200)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(250)),
		rule.Field(&f.EIIN, rule.Max(12)),
		rule.Field(&f.Type, rule.Required, rule.In(models.SchoolTypes...)),
		rule.Field(&f.District, rule.Required, rule.In(profile.Districts...)),
		rule.Field(&f.Upazila, rule.Max(80)),
	)
}

// Values are a school's columns from a form or an imported row.
func (f *Form) Values() db.Values {
	text := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	return db.Values{"name_en": f.NameEn, "name_bn": f.NameBn, "eiin": text(f.EIIN), "type": f.Type, "district": f.District, "upazila": text(f.Upazila)}
}

func eiinTaken(r *web.Request, eiin string, except int64) (bool, error) {
	if eiin == "" {
		return false, nil
	}

	return model.Query[models.School]().WhereEq("eiin", eiin).WhereRaw("id <> ?", except).Exists(r)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := eiinTaken(r, form.EIIN, 0); err != nil || taken {
		return failOr(err, web.Invalid("eiin", "Another school has this EIIN."))
	}
	v := form.Values()
	v["created_at"], v["updated_at"] = date.Now(r), date.Now(r)
	newID, err := db.Table("schools").InsertGetID(r, v)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "school.created", "school", newID, map[string]any{"name": form.NameEn, "district": form.District}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "School added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	school, err := model.FromRoute[models.School](r, "school")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := eiinTaken(r, form.EIIN, school.ID); err != nil || taken {
		return failOr(err, web.Invalid("eiin", "Another school has this EIIN."))
	}
	before := school.NameEn
	if err := model.Update(r, &school, form.Values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "school.updated", "school", school.ID, map[string]any{"from": before, "to": form.Values()}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "School saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	school, err := model.FromRoute[models.School](r, "school")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &school); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "school.deleted", "school", school.ID, map[string]any{"name": school.NameEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "School removed. Its students can pick their school again.")

	return web.Back()
}

func failOr(err error, resp *web.Response) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return resp
}
