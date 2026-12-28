package api

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/look"
	"app/models"
	"app/settings"
)

// Version tells the app the newest version and the oldest one still allowed, by versionCode. The first two fields are
// what older apps read.
func Version(laravelVersion string) func(r *web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		cfg, err := settings.Get(r)
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(map[string]any{
			"app": "prostuti", "laravel": laravelVersion,
			"latest_version": cfg.App.LatestVersion, "latest_name": cfg.App.LatestName,
			"min_version": cfg.App.MinVersion, "update_url": cfg.App.UpdateURL,
			"brand": look.BrandOf(r, cfg.Website),
		})
	}
}

type ClientErrorReport struct {
	Kind        string `json:"kind"`
	Message     string `json:"message"`
	Stack       string `json:"stack"`
	Source      string `json:"source"`
	AppVersion  int    `json:"app_version"`
	VersionName string `json:"version_name"`
	Device      string `json:"device"`
}

func (f *ClientErrorReport) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("js", "crash")),
		rule.Field(&f.Message, rule.Required),
		rule.Field(&f.AppVersion, rule.Between(0, 1_000_000)),
	)
}

// ClientError stores a crash or JavaScript error from the app. Signing in is not needed, so a crash before sign-in is
// still seen; long text is cut rather than refused.
func ClientError(r *web.Request) *web.Response {
	form, err := r.Validate[ClientErrorReport]()
	if err != nil {
		return web.Fail(err)
	}
	report := models.ClientError{
		Kind: form.Kind, Message: cut(form.Message, 1000), Stack: optional(cut(form.Stack, 8000)), Source: optional(cut(form.Source, 300)),
		AppVersion: form.AppVersion, VersionName: optional(cut(form.VersionName, 30)), Device: optional(cut(form.Device, 150)),
		CreatedAt: date.Now(r),
	}
	if user, err := User(r); err == nil && user != nil {
		report.UserID = &user.ID
	}
	if err := model.Create(r, &report); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"ok": true}).WithStatus(201)
}

func cut(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}

	return s
}

func optional(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
