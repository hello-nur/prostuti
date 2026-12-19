package api

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Circulars are the open admission and job circulars for the student's group, soonest deadline first, each with its
// public page so the app can open it.
func Circulars(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	list, err := actions.OpenCirculars(r, user.TrackSlug(), "")
	if err != nil {
		return web.Fail(err)
	}
	type item struct {
		models.Circular
		URL string `json:"url"`
	}
	out := make([]item, len(list))
	for i, c := range list {
		out[i] = item{Circular: c, URL: c.Path()}
	}

	return web.JSON(map[string]any{"circulars": out})
}
