package adminusers

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Role   string `json:"role"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.User]()
	if filters.Role != "" {
		q = q.WhereEq("role", filters.Role)
	}
	if filters.Search != "" {
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", "%"+filters.Search+"%", false).OrWhereLike("email", "%"+filters.Search+"%", false)
		})
	}

	users, err := q.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users", inertia.Props{"users": users, "filters": filters, "roles": models.Roles})
}

type Change struct {
	Role    string `json:"role"`
	Blocked bool   `json:"blocked"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required, rule.In("student", "teacher", "reviewer", "admin")))
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID && (form.Role != string(models.Admin) || form.Blocked) {
		return web.Invalid("role", "You cannot remove your own admin access.")
	}

	values := db.Values{"role": form.Role, "blocked_at": nil}
	if form.Blocked {
		values["blocked_at"] = date.Now(r)
	}
	if err := model.Update(r, &user, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", user.Name+" updated.")

	return web.Back()
}
