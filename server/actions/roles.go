package actions

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/permissions"
	"app/services"
)

var (
	ErrOnlySuperAdmin   = errors.New("only a Super admin can do this")
	ErrLastSuperAdmin   = errors.New("this is the last Super admin: make someone else Super admin first")
	ErrOwnerRole        = errors.New("owner emails in ADMIN_EMAILS always keep Super admin")
	ErrBeyondOwn        = errors.New("you can only give roles whose permissions you hold yourself")
	ErrYourself         = errors.New("you cannot block yourself or take away your own access")
	ErrScopedSuperAdmin = errors.New("super admin cannot be limited to a scope")
	ErrOwnPassword      = errors.New("change your own password from your profile")
	ErrNotAllowed       = auth.Allow(false)
)

// IsOwner reports whether the user's email is one of the owner emails in ADMIN_EMAILS, who always hold Super admin.
func IsOwner(ctx context.Context, user *models.User) bool {
	return user.Email != nil && slices.Contains(services.From(ctx).AdminEmails, strings.ToLower(*user.Email))
}

// FindRole finds a role by its slug.
func FindRole(ctx context.Context, slug string) (models.Role, error) {
	return model.Query[models.Role]().With("permissions").WhereEq("slug", slug).First(ctx)
}

// legacyBySlug is the old users.role value each system role stands for, strongest first.
var legacyBySlug = []struct {
	slug   string
	legacy models.LegacyRole
}{
	{models.SuperAdminRole, models.Admin},
	{models.AdminRole, models.Admin},
	{models.ContentManagerRole, models.ContentManager},
	{models.ReviewerRole, models.Reviewer},
	{models.ExamManagerRole, models.ExamManager},
	{models.TeacherRole, models.Teacher},
}

// SyncLegacyRole keeps users.role in step with the user's roles, so older app versions and code that still reads it see the right thing:
// the strongest matching legacy role, "teacher" for any other role that opens the admin panel, and "student" otherwise.
func SyncLegacyRole(ctx context.Context, user *models.User) error {
	user.Forget()
	access, err := user.Access(ctx)
	if err != nil {
		return err
	}

	legacy := models.StudentRole
	if access.Can(permissions.DashboardView, models.Anywhere) {
		legacy = models.Teacher
		for _, l := range legacyBySlug {
			if slices.ContainsFunc(access.Grants, func(g models.Grant) bool { return g.Role == l.slug }) {
				legacy = l.legacy
				break
			}
		}
	}
	if user.Role == legacy {
		return nil
	}

	return model.Update(ctx, user, db.Values{"role": legacy})
}

// StartingRole gives a new account the role its legacy column names, so every account holds at least one role.
func StartingRole(ctx context.Context, user *models.User) error {
	slug := models.StudentRoleSlug
	for _, l := range legacyBySlug[1:] {
		if l.legacy == user.Role {
			slug = l.slug
			break
		}
	}

	return grant(ctx, user, slug, models.Scope{})
}

// AssignRole gives the user a role without an actor or audit, for seeders and test factories.
func AssignRole(ctx context.Context, user *models.User, slug string, scope models.Scope) error {
	if err := grant(ctx, user, slug, scope); err != nil {
		return err
	}

	return SyncLegacyRole(ctx, user)
}

// GrantOwner makes the user a Super admin, without an actor: for owner emails and the create-admin command.
func GrantOwner(ctx context.Context, user *models.User) error {
	if err := grant(ctx, user, models.SuperAdminRole, models.Scope{}); err != nil {
		return err
	}

	return SyncLegacyRole(ctx, user)
}

func grant(ctx context.Context, user *models.User, slug string, scope models.Scope) error {
	role, err := FindRole(ctx, slug)
	if err != nil {
		return err
	}
	_, _, err = model.UpdateOrCreate[models.UserRole](ctx,
		db.Values{"user_id": user.ID, "role_id": role.ID},
		db.Values{"scope": db.JSON[models.Scope]{V: scope}},
	)
	user.Forget()

	return err
}

// heldRoles describes the user's roles for the audit log.
func heldRoles(ctx context.Context, userID int64) ([]map[string]any, error) {
	held, err := model.Query[models.UserRole]().With("role").WhereEq("user_id", userID).OrderBy("role_id").Get(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]map[string]any, 0, len(held))
	for _, ur := range held {
		out = append(out, map[string]any{"role": ur.Role.Slug, "scope": ur.Scope.V})
	}

	return out, nil
}

func superAdminCount(ctx context.Context) (int, error) {
	return model.Query[models.UserRole]().
		WhereRaw("role_id = (select id from roles where slug = ?)", models.SuperAdminRole).
		WhereRaw("user_id in (select id from users where blocked_at is null)").
		Count(ctx)
}

// keepASuperAdmin runs change and refuses it when it leaves the site without an active Super admin.
func keepASuperAdmin(ctx context.Context, change func(ctx context.Context) error) error {
	before, err := superAdminCount(ctx)
	if err != nil {
		return err
	}
	if err := change(ctx); err != nil {
		return err
	}
	after, err := superAdminCount(ctx)
	if err != nil {
		return err
	}
	if before > 0 && after == 0 {
		return ErrLastSuperAdmin
	}

	return nil
}

// MayManage stops anyone but a Super admin from changing a Super admin's account.
func MayManage(r *web.Request, user *models.User) error {
	actor := models.CurrentUser(r)
	if user.IsSuperAdmin(r) && !actor.IsSuperAdmin(r) {
		return ErrOnlySuperAdmin
	}

	return nil
}

// MayGive checks the actor may hand out this role: Super admin only by a Super admin, and never more than the actor holds.
func MayGive(r *web.Request, role *models.Role) error {
	actor := models.CurrentUser(r)
	access, err := actor.Access(r)
	if err != nil {
		return err
	}
	if access.Super {
		return nil
	}
	if role.Slug == models.SuperAdminRole {
		return ErrOnlySuperAdmin
	}
	own := access.Keys(permissions.Keys())
	for _, key := range role.Keys() {
		if !slices.Contains(own, key) {
			return ErrBeyondOwn
		}
	}

	return nil
}

// GrantRole gives the user a role limited to scope, or changes the scope of a role they already hold. It is audited with before and after.
func GrantRole(r *web.Request, user *models.User, role *models.Role, scope models.Scope) error {
	if err := MayManage(r, user); err != nil {
		return err
	}
	if err := MayGive(r, role); err != nil {
		return err
	}
	if role.Slug == models.SuperAdminRole && !scope.Everywhere() {
		return ErrScopedSuperAdmin
	}

	return changeRoles(r, user, "user.roles_changed", nil, func(ctx context.Context) error {
		return grant(ctx, user, role.Slug, scope)
	})
}

// RevokeRole takes a role away from the user. The last Super admin and owner emails keep theirs.
func RevokeRole(r *web.Request, user *models.User, role *models.Role) error {
	if err := MayManage(r, user); err != nil {
		return err
	}
	if err := MayGive(r, role); err != nil {
		return err
	}
	if role.Slug == models.SuperAdminRole {
		if user.ID == models.CurrentUser(r).ID {
			return ErrYourself
		}
		if IsOwner(r, user) {
			return ErrOwnerRole
		}
	}

	return changeRoles(r, user, "user.roles_changed", nil, func(ctx context.Context) error {
		_, err := db.Table("user_roles").WhereEq("user_id", user.ID).WhereEq("role_id", role.ID).Delete(ctx)
		return err
	})
}

// ChangeAccount is the older Staff and Students pages' single form: it gives the user exactly one role everywhere (when role is
// not nil), blocks or unblocks them, resets two-factor, or changes the staff two-factor policy. It is audited once.
func ChangeAccount(r *web.Request, user *models.User, role *models.Role, blocked, resetTwoFactor bool, twoFactorPolicy *string) error {
	if err := MayManage(r, user); err != nil {
		return err
	}
	if blocked && user.ID == models.CurrentUser(r).ID {
		return ErrYourself
	}
	if role != nil {
		if err := MayGive(r, role); err != nil {
			return err
		}
		if role.Slug != models.SuperAdminRole && IsOwner(r, user) {
			return ErrOwnerRole
		}
	}

	extra := map[string]any{"blocked": blocked, "role": map[string]any{"from": user.Role}}
	values := db.Values{"blocked_at": nil}
	if twoFactorPolicy != nil && *twoFactorPolicy != user.TwoFactorPolicy {
		values["two_factor_policy"] = *twoFactorPolicy
		extra["two_factor_policy"] = map[string]any{"from": user.TwoFactorPolicy, "to": *twoFactorPolicy}
	}
	if blocked {
		values["blocked_at"] = date.Now(r)
		if user.BlockedAt != nil {
			values["blocked_at"] = *user.BlockedAt
		}
	}
	if resetTwoFactor {
		values["two_factor_secret"] = nil
		values["two_factor_recovery_codes"] = nil
		values["two_factor_confirmed_at"] = nil
		extra["two_factor_reset"] = true
	}

	return changeRoles(r, user, "user.updated", extra, func(ctx context.Context) error {
		if role != nil {
			if _, err := db.Table("user_roles").WhereEq("user_id", user.ID).WhereNe("role_id", role.ID).Delete(ctx); err != nil {
				return err
			}
			if err := grant(ctx, user, role.Slug, models.Scope{}); err != nil {
				return err
			}
		}
		if err := model.Update(ctx, user, values); err != nil {
			return err
		}
		if twoFactorPolicy != nil {
			user.TwoFactorPolicy = *twoFactorPolicy
		}

		return nil
	})
}

func changeRoles(r *web.Request, user *models.User, action string, extra map[string]any, change func(ctx context.Context) error) error {
	return db.Transaction(r, func(ctx context.Context) error {
		before, err := heldRoles(ctx, user.ID)
		if err != nil {
			return err
		}
		if err := keepASuperAdmin(ctx, change); err != nil {
			return err
		}
		if err := SyncLegacyRole(ctx, user); err != nil {
			return err
		}
		after, err := heldRoles(ctx, user.ID)
		if err != nil {
			return err
		}

		changes := map[string]any{"roles": map[string]any{"from": before, "to": after}}
		for k, v := range extra {
			changes[k] = v
		}
		if role, ok := changes["role"].(map[string]any); ok {
			role["to"] = user.Role
		}

		return AuditIn(ctx, r, action, "user", user.ID, changes)
	})
}

// SetBlocked blocks or unblocks an account. Nobody blocks themselves, only a Super admin blocks a Super admin, and the last Super admin stays.
func SetBlocked(r *web.Request, user *models.User, blocked bool) error {
	if blocked && user.ID == models.CurrentUser(r).ID {
		return ErrYourself
	}
	if err := MayManage(r, user); err != nil {
		return err
	}

	var at any
	if blocked {
		at = date.Now(r)
	}

	return db.Transaction(r, func(ctx context.Context) error {
		err := keepASuperAdmin(ctx, func(ctx context.Context) error {
			return model.Update(ctx, user, db.Values{"blocked_at": at})
		})
		if err != nil {
			return err
		}

		return AuditIn(ctx, r, "user.blocked", "user", user.ID, map[string]any{"blocked": blocked})
	})
}

// SetTemporaryPassword replaces the user's password, which signs them out everywhere, and makes them choose their own at their next sign-in.
func SetTemporaryPassword(r *web.Request, user *models.User, password string) error {
	if user.ID == models.CurrentUser(r).ID {
		return ErrOwnPassword
	}
	if err := MayManage(r, user); err != nil {
		return err
	}

	hashed, err := hash.Make(r, password)
	if err != nil {
		return err
	}
	if err := model.Update(r, user, db.Values{"password": hashed, "must_change_password": true}); err != nil {
		return err
	}

	return Audit(r, "staff.password_reset", "user", user.ID, nil)
}

// Refused turns a refusal from these rules into a form error on field, and anything else into a failure.
func Refused(field string, err error) *web.Response {
	for _, refusal := range []error{ErrOnlySuperAdmin, ErrLastSuperAdmin, ErrOwnerRole, ErrBeyondOwn, ErrYourself, ErrScopedSuperAdmin, ErrOwnPassword} {
		if errors.Is(err, refusal) {
			return web.Invalid(field, refusal.Error())
		}
	}

	return web.Fail(err)
}

// MayActOn checks the actor may change this account: staff accounts need staff.manage, students need studentPermission
// in a scope that covers them.
func MayActOn(r *web.Request, user *models.User, studentPermission string) error {
	actor := models.CurrentUser(r)
	if user.IsStaff() {
		return auth.Authorize(r, models.Allowed(permissions.StaffManage, models.Anywhere))
	}
	target, err := models.StudentTarget(r, user.ID)
	if err != nil {
		return err
	}
	if actor.Can(r, studentPermission, target) {
		return nil
	}
	if actor.Can(r, permissions.StudentsView, target) {
		return ErrNotAllowed
	}

	return auth.DenyAsNotFound()
}
