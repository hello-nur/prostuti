// Package adminstudents lists students for admins, who may block them or give them a staff role.
package adminstudents

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profile"
	"app/models"
)

type Filters struct {
	Search   string `json:"search"`
	Level    string `json:"level"`
	Track    string `json:"track"`
	District string `json:"district"`
	Blocked  bool   `json:"blocked"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.User]().With("student").WhereEq("role", models.StudentRole)
	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", like, false).OrWhereLike("email", like, false).OrWhereLike("phone", like, false)
		})
	}
	if filters.Level != "" || filters.Track != "" || filters.District != "" {
		q = q.WhereHas("student", func(q *model.Builder[models.Student]) *model.Builder[models.Student] {
			if filters.Level != "" {
				q = q.WhereEq("level", filters.Level)
			}
			if filters.Track != "" {
				q = q.WhereEq("track", filters.Track)
			}
			if filters.District != "" {
				q = q.WhereEq("district", filters.District)
			}
			return q
		})
	}
	if filters.Blocked {
		q = q.WhereNotNull("blocked_at")
	}

	students, err := q.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] { return q.OrderBy("sort") }).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Students", inertia.Props{
		"students":  students,
		"filters":   filters,
		"levels":    levels,
		"districts": profile.Districts,
		"roles":     models.Roles,
	})
}

type Change struct {
	Role    string `json:"role"`
	Blocked bool   `json:"blocked"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required, rule.In(models.RoleNames()...)))
}

// Update blocks or unblocks a student, or gives them a staff role (their study profile stays).
func Update(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().WhereEq("role", models.StudentRole).FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"role": form.Role, "blocked_at": nil}
	if form.Blocked {
		values["blocked_at"] = date.Now(r)
	}
	if err := model.Update(r, &user, values); err != nil {
		return web.Fail(err)
	}

	changes := map[string]any{"role": map[string]any{"from": models.StudentRole, "to": form.Role}, "blocked": form.Blocked}
	if err := actions.Audit(r, "user.updated", "user", user.ID, changes); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", user.Name+" updated.")

	return web.Back()
}
