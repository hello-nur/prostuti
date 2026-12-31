// Package adminsearchoverrides gives one page search words of its own, or hides it from search engines.
package adminsearchoverrides

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/seo"
)

type Form struct {
	Address       string `json:"address"`
	TitleBn       string `json:"title_bn"`
	TitleEn       string `json:"title_en"`
	DescriptionBn string `json:"description_bn"`
	DescriptionEn string `json:"description_en"`
	Hidden        bool   `json:"hidden"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Address, rule.Required, rule.Max(300)),
		rule.Field(&f.TitleBn, rule.Max(150)),
		rule.Field(&f.TitleEn, rule.Max(150)),
		rule.Field(&f.DescriptionBn, rule.Max(400)),
		rule.Field(&f.DescriptionEn, rule.Max(400)),
	)
}

// Store saves a page's words. A page that has some already gets the new ones.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	path, err := seo.MainPath(r, form.Address)
	if err != nil {
		return web.Fail(err)
	}
	next := models.SearchOverride{
		Path: path, TitleBn: strings.TrimSpace(form.TitleBn), TitleEn: strings.TrimSpace(form.TitleEn),
		DescriptionBn: strings.TrimSpace(form.DescriptionBn), DescriptionEn: strings.TrimSpace(form.DescriptionEn), Hidden: form.Hidden,
	}
	switch {
	case path == "":
		return web.Invalid("address", "This is not a page that search engines read. Copy the address of a public page from your browser.")
	case len(path) > 200:
		return web.Invalid("address", "This address is too long.")
	case path == "/" && form.Hidden:
		return web.Invalid("hidden", "The home page cannot be hidden.")
	case !next.Hidden && next.TitleBn+next.TitleEn+next.DescriptionBn+next.DescriptionEn == "":
		return web.Invalid("title_bn", "Write a title or a description, or hide the page.")
	}
	pages, err := seo.Overrides(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := seo.SaveOverride(r, next); err != nil {
		return web.Fail(err)
	}
	var from any
	if old, ok := pages[path]; ok {
		from = old
	}
	if err := actions.Audit(r, "search.override_saved", "search_override", 0, map[string]any{"from": from, "to": next}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved for "+path+".")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.SearchOverride](r, "override")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &page); err != nil {
		return web.Fail(err)
	}
	if err := seo.ForgetOverrides(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "search.override_deleted", "search_override", page.ID, map[string]any{"from": page}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The page uses the words of its kind again.")

	return web.Back()
}
