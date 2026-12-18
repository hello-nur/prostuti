// Package adminmetricruns works the success measures out again on request, instead of waiting for the nightly job.
package adminmetricruns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	if err := actions.RecordMetrics(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "metrics.recalculated", "metrics", 0, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Measures worked out again.")

	return web.Back()
}
