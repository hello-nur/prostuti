// Package userroles gives a user a role limited to some levels, tracks, subjects, districts or schools, or takes it away.
package userroles

import (
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profile"
	"app/models"
	"app/permissions"
)

type Grant struct {
	RoleID int64        `json:"role_id"`
	Scope  models.Scope `json:"scope"`
}

func (f *Grant) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RoleID, rule.Required, model.Exists[models.Role]()),
		rule.Field(&f.Scope.Levels, rule.Max(20), rule.Each(rule.Max(30))),
		rule.Field(&f.Scope.Tracks, rule.Max(40), rule.Each(rule.Max(40))),
		rule.Field(&f.Scope.Subjects, rule.Max(60), rule.Each(rule.Max(40))),
		rule.Field(&f.Scope.Districts, rule.Max(64), rule.Each(rule.In(profile.Districts...))),
		rule.Field(&f.Scope.Schools, rule.Max(20), rule.Each(rule.Required, rule.Max(255))),
	)
}

// Store gives the user the role in the scope, or changes the scope when they already hold it.
func Store(r *web.Request) *web.Response {
	if err := mayAssign(r); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Grant]()
	if err != nil {
		return web.Fail(err)
	}
	scope, resp := checkScope(r, form.Scope)
	if resp != nil {
		return resp
	}

	role, err := model.Query[models.Role]().With("permissions").Find(r, form.RoleID)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.GrantRole(r, &user, &role, scope); err != nil {
		return actions.Refused("role_id", err)
	}

	inertia.Flash(r, "toast", user.Name+" is now "+role.NameEn+".")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := mayAssign(r); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	role, err := model.Query[models.Role]().With("permissions").FromRoute(r, "role")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RevokeRole(r, &user, &role); err != nil {
		return actions.Refused("role_id", err)
	}

	inertia.Flash(r, "toast", role.NameEn+" taken away from "+user.Name+".")

	return web.Back()
}

func mayAssign(r *web.Request) error {
	if models.CurrentUser(r).Can(r, permissions.StaffManage, models.Anywhere) {
		return nil
	}

	return actions.ErrNotAllowed
}

// checkScope keeps only levels, tracks and subjects that exist, so a typo cannot widen or silently empty a scope.
func checkScope(r *web.Request, scope models.Scope) (models.Scope, *web.Response) {
	for _, f := range []struct {
		field, table string
		values       *[]string
	}{
		{"scope.levels", "levels", &scope.Levels},
		{"scope.tracks", "tracks", &scope.Tracks},
		{"scope.subjects", "subjects", &scope.Subjects},
	} {
		*f.values = tidy(*f.values)
		if len(*f.values) == 0 {
			continue
		}
		known, err := knownSlugs(r, f.table, *f.values)
		if err != nil {
			return scope, web.Fail(err)
		}
		for _, v := range *f.values {
			if !slices.Contains(known, v) {
				return scope, web.Invalid(f.field, "Unknown: "+v)
			}
		}
	}
	scope.Districts = tidy(scope.Districts)
	scope.Schools = tidy(scope.Schools)

	return scope, nil
}

func knownSlugs(r *web.Request, table string, slugs []string) ([]string, error) {
	switch table {
	case "levels":
		return model.Query[models.Level]().WhereIn("slug", slugs).Pluck[string](r, "slug")
	case "tracks":
		return model.Query[models.Track]().WhereIn("slug", slugs).Pluck[string](r, "slug")
	default:
		return model.Query[models.Subject]().WhereIn("slug", slugs).Pluck[string](r, "slug")
	}
}

func tidy(values []string) []string {
	out := []string{}
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}

	return out
}
