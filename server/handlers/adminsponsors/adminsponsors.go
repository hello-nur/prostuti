// Package adminsponsors adds the sponsors credited on track pages, with their logo and link.
package adminsponsors

import (
	"io"
	"slices"
	"strings"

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
	Name   string      `json:"name"`
	Link   string      `json:"link"`
	Tracks []string    `json:"tracks"`
	Active bool        `json:"active"`
	Logo   *web.Upload `json:"logo"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Link, rule.Required, rule.Max(500), rule.URL, rule.URLSchemes("https", "http")),
		rule.Field(&f.Tracks, rule.Max(100), rule.Each(model.Exists[models.Track]("slug"))),
		rule.Field(&f.Logo, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(300)),
	)
}

// youngTracks drops the Class 1–5 groups: their pages never credit a sponsor.
func youngTracks(r *web.Request, tracks []string) ([]string, error) {
	young, err := db.Table("tracks").Join("levels", "levels.id", "=", "tracks.level_id").
		WhereEq("levels.slug", actions.YoungLevel).Pluck[string](r, "tracks.slug")
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(slices.Clone(tracks), func(t string) bool { return slices.Contains(young, t) }), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := youngTracks(r, form.Tracks)
	if err != nil {
		return web.Fail(err)
	}
	s := models.Sponsor{Name: form.Name, Link: form.Link, Tracks: db.JSON[[]string]{V: tracks}, Active: form.Active, CreatedBy: &models.CurrentUser(r).ID}
	if form.Logo != nil {
		file, err := form.Logo.Open()
		if err != nil {
			return web.Fail(err)
		}
		data, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			return web.Fail(err)
		}
		ext := strings.ToLower(form.Logo.Extension())
		if ext == "jpeg" {
			ext = "jpg"
		}
		path, err := actions.StoreMedia(r, "sponsors", ext, data)
		if err != nil {
			return web.Fail(err)
		}
		s.LogoPath = &path
	}
	if err := model.Create(r, &s); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "sponsor.created", "sponsor", s.ID, map[string]any{"name": s.Name, "link": s.Link, "tracks": tracks}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Sponsor added.")

	return web.Back()
}

// Update changes the name, link, groups and whether the credit shows; the logo stays.
func Update(r *web.Request) *web.Response {
	s, err := model.FromRoute[models.Sponsor](r, "sponsor")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := youngTracks(r, form.Tracks)
	if err != nil {
		return web.Fail(err)
	}
	before := map[string]any{"name": s.Name, "link": s.Link, "tracks": s.Tracks.V, "active": s.Active}
	if err := model.Update(r, &s, db.Values{"name": form.Name, "link": form.Link, "tracks": db.JSON[[]string]{V: tracks}, "active": form.Active}); err != nil {
		return web.Fail(err)
	}
	after := map[string]any{"name": form.Name, "link": form.Link, "tracks": tracks, "active": form.Active}
	if err := actions.Audit(r, "sponsor.updated", "sponsor", s.ID, map[string]any{"from": before, "to": after}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Sponsor saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	s, err := model.FromRoute[models.Sponsor](r, "sponsor")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &s); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "sponsor.deleted", "sponsor", s.ID, map[string]any{"name": s.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Sponsor removed.")

	return web.Back()
}
