// Package adminmenu shows every admin page the signed-in staff member may open, with what each one is for.
package adminmenu

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(*web.Request) *web.Response {
	return inertia.Render("Admin/Menu", nil)
}
