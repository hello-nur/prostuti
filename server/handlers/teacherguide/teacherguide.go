// Package teacherguide is the public page that shows teachers what they can do here and how to begin.
package teacherguide

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/settings"
)

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Guide", inertia.Props{"registration": cfg.Registration})
}
