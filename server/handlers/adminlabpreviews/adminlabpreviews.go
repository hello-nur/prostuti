// Package adminlabpreviews shows staff the 3D lab as a class sees it, also while the lab is closed.
package adminlabpreviews

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/lab"
	"app/models"
	"app/settings"
)

type query struct {
	Stage string `json:"stage"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[query]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(models.LabStages, q.Stage) {
		q.Stage = models.LabStages[0]
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := lab.Subjects(r, cfg.Lab.Subjects, q.Stage)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/LabPreview", inertia.Props{"stage": q.Stage, "subjects": subjects, "readings": cfg.Lab.Readings})
}
