// Package adminwebsite sets the website's name, logo, icon and details.
package adminwebsite

import (
	"context"
	"io"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/look"
	"app/models"
	"app/settings"
)

// MaxKB is the largest picture that can be uploaded; it is made much smaller before it is stored.
const MaxKB = 5120

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Website", inertia.Props{"website": look.BrandOf(r, cfg.Website)})
}

// Form is the page. A picture left out stays as it is; Remove lists those to take away.
type Form struct {
	NameEn    string `json:"name_en"`
	NameBn    string `json:"name_bn"`
	TaglineEn string `json:"tagline_en"`
	TaglineBn string `json:"tagline_bn"`
	ShowName  bool   `json:"show_name"`
	Address   string `json:"address"`
	Facebook  string `json:"facebook"`
	YouTube   string `json:"youtube"`

	Logo     *web.Upload `json:"logo_file"`
	LogoDark *web.Upload `json:"logo_dark_file"`
	Icon     *web.Upload `json:"icon_file"`
	Remove   []string    `json:"remove"`
}

func (f *Form) Rules() validation.Rules {
	picture := []validation.Rule{rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(MaxKB)}
	// The Android app puts the name into its pages as it is.
	plain := rule.Message(rule.Regex(`^[^<>"]+$`), "Leave out the signs < > and \".")
	link := func(address string) []validation.Rule {
		return []validation.Rule{rule.Max(300), rule.When(address != "", rule.URL, rule.URLSchemes("https"))}
	}

	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Between(2, 40), plain),
		rule.Field(&f.NameBn, rule.Required, rule.Between(2, 40), plain),
		rule.Field(&f.TaglineEn, rule.Max(160)),
		rule.Field(&f.TaglineBn, rule.Max(160)),
		rule.Field(&f.Address, rule.Max(200)),
		rule.Field(&f.Facebook, link(f.Facebook)...),
		rule.Field(&f.YouTube, link(f.YouTube)...),
		rule.Field(&f.Logo, picture...),
		rule.Field(&f.LogoDark, picture...),
		rule.Field(&f.Icon, picture...),
		rule.Field(&f.Remove, rule.Each(rule.In("logo", "logo_dark", "icon"))),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	old := cfg.Website
	next := settings.Website{
		NameEn: strings.TrimSpace(form.NameEn), NameBn: strings.TrimSpace(form.NameBn), ShowName: form.ShowName,
		TaglineEn: strings.TrimSpace(form.TaglineEn), TaglineBn: strings.TrimSpace(form.TaglineBn),
		Address: strings.TrimSpace(form.Address), Facebook: form.Facebook, YouTube: form.YouTube,
		Logo: old.Logo, LogoDark: old.LogoDark, Icon: old.Icon,
	}
	pictures := map[string]*string{"logo": &next.Logo, "logo_dark": &next.LogoDark, "icon": &next.Icon}
	for _, name := range form.Remove {
		*pictures[name] = ""
	}
	// A replaced picture stays on the disk, because installed copies of the site and open pages still ask for it.
	for _, p := range []struct {
		name   string
		upload *web.Upload
		store  func(context.Context, []byte) (string, error)
	}{{"logo", form.Logo, actions.StoreSiteLogo}, {"logo_dark", form.LogoDark, actions.StoreSiteLogo}, {"icon", form.Icon, actions.StoreSiteIcon}} {
		if p.upload == nil {
			continue
		}
		data, err := read(p.upload)
		if err != nil {
			return web.Fail(err)
		}
		path, err := p.store(r, data)
		if reason, ok := actions.SitePictureProblem(err); ok {
			return web.Invalid(p.name+"_file", reason)
		}
		if err != nil {
			return web.Fail(err)
		}
		*pictures[p.name] = path
	}

	cfg.Website = next
	cfg.Rename(old)
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.website_updated", "settings", 0, map[string]any{"from": old, "to": next}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Website settings saved.")

	return web.Back()
}

func read(upload *web.Upload) ([]byte, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return io.ReadAll(file)
}
