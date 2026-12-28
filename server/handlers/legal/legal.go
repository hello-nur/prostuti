// Package legal shows the privacy policy and the terms of use to everyone, signed in or not.
package legal

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/legal"
)

func Privacy(r *web.Request) *web.Response {
	return show(r, legal.Privacy)
}

func Terms(r *web.Request) *web.Response {
	return show(r, legal.Terms)
}

func show(r *web.Request, page string) *web.Response {
	text, err := legal.Current(r, page)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Legal", inertia.Props{"page": page, "text": text})
}
