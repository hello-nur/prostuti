// Package schoolsearch finds schools by name or EIIN for the school picker on the profile page.
package schoolsearch

import (
	"go.laravel.com/web"

	"app/actions"
)

type Query struct {
	Q        string `json:"q"`
	District string `json:"district"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	schools, err := actions.SearchSchools(r, q.Q, q.District)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"schools": schools})
}
