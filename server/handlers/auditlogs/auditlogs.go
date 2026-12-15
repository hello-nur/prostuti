// Package auditlogs shows admins who changed what in the panel.
package auditlogs

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Action string `json:"action"`
	UserID int64  `json:"user_id"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.AuditLog]().With("user")
	if filters.Action != "" {
		q = q.WhereLike("action", strings.TrimSpace(filters.Action)+"%", false)
	}
	if filters.UserID != 0 {
		q = q.WhereEq("user_id", filters.UserID)
	}

	logs, err := q.OrderByDesc("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Audit", inertia.Props{"logs": logs.WithQueryString(), "filters": filters})
}
