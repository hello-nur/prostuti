// Package adminapp sets the Android app's latest and minimum versions and lists the errors phones report.
package adminapp

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type listQuery struct {
	Version int `json:"version"`
}

func Edit(r *web.Request) *web.Response {
	q, err := r.Query[listQuery]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	errors := model.Query[models.ClientError]().OrderByDesc("id")
	if q.Version > 0 {
		errors = errors.WhereEq("app_version", q.Version)
	}
	page, err := errors.Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/App", inertia.Props{"app": cfg.App, "errors": page, "version": q.Version})
}

type Form struct {
	settings.AppVersions `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LatestVersion, rule.Between(0, 1_000_000)),
		rule.Field(&f.LatestName, rule.Max(30)),
		rule.Field(&f.MinVersion, rule.Between(0, 1_000_000)),
		rule.Field(&f.UpdateURL, rule.Required, rule.Max(300), rule.URLSchemes("https")),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.MinVersion > form.LatestVersion {
		return web.Invalid("min_version", "The minimum version cannot be newer than the latest version.")
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.App
	cfg.App = form.AppVersions
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.app_versions_updated", "settings", 0, map[string]any{"from": old, "to": cfg.App}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "App versions saved.")

	return web.Back()
}
