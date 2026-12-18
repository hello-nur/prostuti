// Package adminroles lets the Super admin create, rename and delete roles and tick the permissions each one holds.
package adminroles

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

type listedRole struct {
	models.Role
	Keys  []string `json:"keys"`
	Users int      `json:"users"`
}

func Index(r *web.Request) *web.Response {
	roles, err := model.Query[models.Role]().With("permissions").OrderByDesc("is_system").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := db.Select[struct {
		RoleID int64 `db:"role_id"`
		Users  int   `db:"users"`
	}](r, "select role_id, cast(count(*) as integer) as users from user_roles group by role_id")
	if err != nil {
		return web.Fail(err)
	}

	listed := make([]listedRole, len(roles))
	for i, role := range roles {
		keys := role.Keys()
		if role.Slug == models.SuperAdminRole {
			keys = permissions.Keys()
		}
		listed[i] = listedRole{Role: role, Keys: keys}
		listed[i].Permissions = nil
		for _, c := range counts {
			if c.RoleID == role.ID {
				listed[i].Users = c.Users
			}
		}
	}

	return inertia.Render("Admin/Roles", inertia.Props{
		"roles":       listed,
		"permissions": permissions.All,
		"groups":      permissions.Groups,
		"canEdit":     models.CurrentUser(r).IsSuperAdmin(r),
	})
}

type Form struct {
	NameEn      string   `json:"name_en"`
	NameBn      string   `json:"name_bn"`
	Permissions []string `json:"permissions"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(100)),
		rule.Field(&f.Permissions, rule.Each(rule.In(permissions.Keys()...))),
	)
}

// Only a Super admin edits roles, even if another role was given roles.manage.
func superOnly(r *web.Request) *web.Response {
	if !models.CurrentUser(r).IsSuperAdmin(r) {
		return web.Invalid("name_en", actions.ErrOnlySuperAdmin.Error())
	}

	return nil
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

func Store(r *web.Request) *web.Response {
	if resp := superOnly(r); resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	base := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(form.NameEn), "_"), "_")
	if base == "" {
		base = "role"
	}
	slug := base
	for i := 2; ; i++ {
		taken, err := model.Query[models.Role]().WhereEq("slug", slug).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !taken {
			break
		}
		slug = fmt.Sprintf("%s_%d", base, i)
	}

	role := models.Role{Slug: slug, NameEn: form.NameEn, NameBn: form.NameBn}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}
		if err := setPermissions(ctx, role.ID, form.Permissions); err != nil {
			return err
		}

		return actions.AuditIn(ctx, r, "role.created", "role", role.ID, map[string]any{
			"slug": slug, "name_en": form.NameEn, "name_bn": form.NameBn, "permissions": clean(form.Permissions),
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", form.NameEn+" role created.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if resp := superOnly(r); resp != nil {
		return resp
	}
	role, err := model.Query[models.Role]().With("permissions").FromRoute(r, "role")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := map[string]any{"name_en": role.NameEn, "name_bn": role.NameBn, "permissions": role.Keys()}
	after := map[string]any{"name_en": form.NameEn, "name_bn": form.NameBn, "permissions": clean(form.Permissions)}
	// Super admin always holds every permission, including ones later phases add.
	if role.Slug == models.SuperAdminRole {
		after["permissions"] = role.Keys()
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &role, db.Values{"name_en": form.NameEn, "name_bn": form.NameBn}); err != nil {
			return err
		}
		if role.Slug != models.SuperAdminRole {
			if err := setPermissions(ctx, role.ID, form.Permissions); err != nil {
				return err
			}
			// Only the panel permission decides the legacy role column, so holders need syncing only when it changes.
			if slices.Contains(role.Keys(), permissions.DashboardView) != slices.Contains(form.Permissions, permissions.DashboardView) {
				if err := syncHolders(ctx, role.ID); err != nil {
					return err
				}
			}
		}

		return actions.AuditIn(ctx, r, "role.updated", "role", role.ID, map[string]any{"from": before, "to": after})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", form.NameEn+" role saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if resp := superOnly(r); resp != nil {
		return resp
	}
	role, err := model.Query[models.Role]().With("permissions").FromRoute(r, "role")
	if err != nil {
		return web.Fail(err)
	}
	if role.IsSystem {
		return web.Invalid("name_en", "Built-in roles cannot be deleted. Untick their permissions instead.")
	}

	holders, err := model.Query[models.UserRole]().WhereEq("role_id", role.ID).Pluck[int64](r, "user_id")
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &role); err != nil {
			return err
		}
		if err := syncUsers(ctx, holders); err != nil {
			return err
		}

		return actions.AuditIn(ctx, r, "role.deleted", "role", role.ID, map[string]any{
			"slug": role.Slug, "name_en": role.NameEn, "permissions": role.Keys(), "users": holders,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", role.NameEn+" role deleted.")

	return web.RedirectRoute("admin.roles.index")
}

func clean(keys []string) []string {
	out := slices.Clone(keys)
	slices.Sort(out)

	return slices.Compact(out)
}

func setPermissions(ctx context.Context, roleID int64, keys []string) error {
	if _, err := db.Table("role_permissions").WhereEq("role_id", roleID).Delete(ctx); err != nil {
		return err
	}
	for _, key := range clean(keys) {
		if err := model.Create(ctx, &models.RolePermission{RoleID: roleID, Permission: key}); err != nil {
			return err
		}
	}

	return nil
}

// syncHolders keeps the legacy role column right for everyone holding the role, since its permissions changed.
func syncHolders(ctx context.Context, roleID int64) error {
	ids, err := model.Query[models.UserRole]().WhereEq("role_id", roleID).Pluck[int64](ctx, "user_id")
	if err != nil {
		return err
	}

	return syncUsers(ctx, ids)
}

func syncUsers(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return err
	}
	for i := range users {
		if err := actions.SyncLegacyRole(ctx, &users[i]); err != nil {
			return err
		}
	}

	return nil
}
