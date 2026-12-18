// Package accountexports lets students download everything Prostuti keeps about them.
package accountexports

import (
	"encoding/json"
	"time"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	data, err := actions.ExportAccount(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	name := "prostuti-data-" + data.ExportedAt.In(actions.Dhaka).Format(time.DateOnly) + ".json"

	return web.Text(string(body)).
		WithHeader("Content-Type", "application/json; charset=utf-8").
		WithHeader("Content-Disposition", `attachment; filename="`+name+`"`).
		WithHeader("Cache-Control", "no-store")
}
