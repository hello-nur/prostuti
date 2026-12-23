// Package adminofficial lets staff choose which official pages the site collects from, check one now, and hide an item
// that students do not need.
package adminofficial

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/official"
)

func Index(r *web.Request) *web.Response {
	sources, err := model.Query[models.OfficialSource]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.OfficialItem]().With("source").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	papers, err := model.Query[models.PaperLink]().OrderByDesc("year").OrderByDesc("level").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := model.Query[models.Track]().WhereRaw("level_id in (select id from levels where slug in ('ssc', 'hsc'))").
		OrderBy("level_id").OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Official", inertia.Props{
		"sources": sources, "items": items, "papers": papers, "tracks": tracks, "boards": models.GeneralBoards,
	})
}

type Form struct {
	NameEn  string `json:"name_en"`
	NameBn  string `json:"name_bn"`
	URL     string `json:"url"`
	Kind    string `json:"kind"`
	Collect bool   `json:"collect"`
	Active  bool   `json:"active"`
	// HideGuides keeps the marking guides of this source from students.
	HideGuides bool `json:"hide_guides"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(150)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(150)),
		rule.Field(&f.URL, rule.Required, rule.Max(500)),
		rule.Field(&f.Kind, rule.When(f.Kind != "", rule.In(official.Kinds...))),
		rule.Field(&f.Collect),
		rule.Field(&f.Active),
		rule.Field(&f.HideGuides),
	)
}

func (f *Form) values() db.Values {
	return db.Values{"name_en": f.NameEn, "name_bn": f.NameBn, "url": f.URL, "kind": f.Kind, "collect": f.Collect, "active": f.Active, "hide_guides": f.HideGuides}
}

// taken checks the address: it must be a government site and not in the list yet.
func (f *Form) taken(r *web.Request, id int64) (*web.Response, error) {
	if !actions.OfficialAddress(f.URL) {
		return web.Invalid("url", "Use a page on a .gov.bd site."), nil
	}
	exists, err := model.Query[models.OfficialSource]().WhereEq("url", f.URL).WhereRaw("id <> ?", id).Exists(r)
	if exists {
		return web.Invalid("url", "This page is already in the list."), nil
	}

	return nil, err
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if res, err := form.taken(r, 0); err != nil {
		return web.Fail(err)
	} else if res != nil {
		return res
	}
	source := models.OfficialSource{
		NameEn: form.NameEn, NameBn: form.NameBn, URL: form.URL, Kind: form.Kind, Collect: form.Collect, Active: form.Active,
		HideGuides: form.HideGuides, Sort: 100,
	}
	if err := model.Create(r, &source); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "official_source.created", "official_source", source.ID, form.values()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Source added. Press Check now to read it.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.OfficialSource](r, "source")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if res, err := form.taken(r, source.ID); err != nil {
		return web.Fail(err)
	} else if res != nil {
		return res
	}
	before := source
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &source, form.values()); err != nil || before.HideGuides == form.HideGuides {
			return err
		}
		_, err := db.Table("official_items").WhereEq("source_id", source.ID).WhereRaw("title ~* ?", official.GuidePattern).
			Update(ctx, db.Values{"hidden": form.HideGuides})

		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "official_source.updated", "official_source", source.ID, map[string]any{
		"from": map[string]any{"url": before.URL, "collect": before.Collect, "active": before.Active, "hide_guides": before.HideGuides}, "to": form.values(),
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Source saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.OfficialSource](r, "source")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &source); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "official_source.deleted", "official_source", source.ID, map[string]any{"url": source.URL}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Source and its items removed.")

	return web.Back()
}

// Check reads a source now instead of waiting for the next round.
func Check(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.OfficialSource](r, "source")
	if err != nil {
		return web.Fail(err)
	}
	added, err := actions.CheckOfficialSource(r, &source)
	if err != nil {
		return web.Fail(err)
	}
	message := fmt.Sprintf("%s checked: %d new.", source.NameEn, added)
	if source.Problem != nil {
		message = *source.Problem
	}
	inertia.Flash(r, "toast", message)

	return web.Back()
}

type ItemForm struct {
	Hidden bool   `json:"hidden"`
	Kind   string `json:"kind"`
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Hidden), rule.Field(&f.Kind, rule.Required, rule.In(official.Kinds...)))
}

// UpdateItem hides or shows an item, or moves it to another tab.
func UpdateItem(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.OfficialItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &item, db.Values{"hidden": form.Hidden, "kind": form.Kind}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "official_item.updated", "official_item", item.ID, map[string]any{"hidden": form.Hidden, "kind": form.Kind}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}
