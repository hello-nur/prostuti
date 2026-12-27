// Package adminstudents lists students for admins, who may block them or give them a staff role.
package adminstudents

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminstaff"
	"app/handlers/profile"
	"app/models"
	"app/permissions"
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

	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.StudentsView)

	q := actions.InStudentScope(model.Query[models.User]().With("student").WhereEq("role", models.StudentRole), "id", scopes, everywhere)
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
		"students":  students.WithQueryString(),
		"filters":   filters,
		"levels":    levels,
		"districts": profile.Districts,
		"roles":     models.LegacyRoles,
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
	me := models.CurrentUser(r)
	target, err := models.StudentTarget(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !me.Can(r, permissions.StudentsView, target) {
		return web.Fail(auth.DenyAsNotFound())
	}
	if form.Role != string(models.StudentRole) && !me.Can(r, permissions.StaffManage, models.Anywhere) {
		return web.Invalid("role", "Only people who manage staff can give a staff role.")
	}
	if form.Blocked != (user.BlockedAt != nil) && !me.Can(r, permissions.StudentsBlock, target) {
		return web.Invalid("role", "You cannot block accounts.")
	}

	return adminstaff.ChangeAccount(r, &user, adminstaff.Change{Role: form.Role, Blocked: form.Blocked})
}
