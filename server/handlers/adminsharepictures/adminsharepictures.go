// Package adminsharepictures sets the picture that shows with a link to the site in other apps.
package adminsharepictures

import (
	"io"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/seo"
	"app/settings"
)

// MaxKB is the largest picture that can be uploaded.
const MaxKB = 5120

// Form holds the new picture. Without one, the picture the site came with is used again.
type Form struct {
	File *web.Upload `json:"picture"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(MaxKB)))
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
	old := cfg.Search
	cfg.Search.Share = ""
	if form.File != nil {
		file, err := form.File.Open()
		if err != nil {
			return web.Fail(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			return web.Fail(err)
		}
		cfg.Search.Share, err = actions.StoreSharePicture(r, data, seo.ShareWidth, seo.ShareHeight)
		if reason, ok := actions.SitePictureProblem(err); ok {
			return web.Invalid("picture", reason)
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "search.picture_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Search}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Share picture saved.")

	return web.Back()
}
