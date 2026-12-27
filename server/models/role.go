package models

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/permissions"
)

// Slugs of the roles the first migration seeds. System roles can be renamed and re-ticked but never deleted.
const (
	SuperAdminRole     = "super_admin"
	AdminRole          = "admin"
	ContentManagerRole = "content_manager"
	ReviewerRole       = "reviewer"
	ExamManagerRole    = "exam_manager"
	TeacherRole        = "teacher"
	SupportRole        = "support"
	AnalystRole        = "analyst"
	StudentRoleSlug    = "student"
)

// Role is a named set of permissions that the owner edits on the Roles screen.
type Role struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	NameEn    string    `json:"name_en"`
	NameBn    string    `json:"name_bn"`
	IsSystem  bool      `json:"is_system" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Permissions []RolePermission `json:"permissions,omitzero" model:"has_many"`
}

// Keys lists the role's permission keys. Load Permissions first.
func (r *Role) Keys() []string {
	keys := make([]string, len(r.Permissions))
	for i, p := range r.Permissions {
		keys[i] = p.Permission
	}
	slices.Sort(keys)

	return keys
}

type RolePermission struct {
	ID         int64  `json:"-"`
	RoleID     int64  `json:"-"`
	Permission string `json:"permission"`
}

// Scope limits a role to some levels, tracks, subjects (all by slug), districts or schools. An empty list means everywhere.
type Scope struct {
	Levels    []string `json:"levels,omitempty"`
	Tracks    []string `json:"tracks,omitempty"`
	Subjects  []string `json:"subjects,omitempty"`
	Districts []string `json:"districts,omitempty"`
	Schools   []string `json:"schools,omitempty"`
}

func (s Scope) Everywhere() bool {
	return len(s.Levels) == 0 && len(s.Tracks) == 0 && len(s.Subjects) == 0 && len(s.Districts) == 0 && len(s.Schools) == 0
}

// Target is what a scoped check is about, such as a question's subject with its tracks and levels, or a student's district and school.
// A dimension the target leaves empty is not checked.
type Target struct {
	Levels    []string
	Tracks    []string
	Subjects  []string
	Districts []string
	Schools   []string
}

// Anywhere is the target of a check that only asks whether the user holds a permission at all, in any scope.
var Anywhere = Target{}

func (s Scope) covers(t Target) bool {
	match := func(scope, target []string) bool {
		if len(scope) == 0 || len(target) == 0 {
			return true
		}
		return slices.ContainsFunc(target, func(v string) bool {
			return slices.ContainsFunc(scope, func(s string) bool { return strings.EqualFold(s, v) })
		})
	}

	return match(s.Levels, t.Levels) && match(s.Tracks, t.Tracks) && match(s.Subjects, t.Subjects) &&
		match(s.Districts, t.Districts) && match(s.Schools, t.Schools)
}

// UserRole gives a user a role, limited to a scope.
type UserRole struct {
	ID        int64          `json:"id"`
	UserID    int64          `json:"user_id"`
	RoleID    int64          `json:"role_id"`
	Scope     db.JSON[Scope] `json:"scope"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`

	Role *Role `json:"role,omitzero" model:"belongs_to"`
}

// Access is what a user may do: each role they hold with its permissions and scope.
type Access struct {
	Super  bool
	Grants []Grant
}

type Grant struct {
	Role        string
	Name        string
	Permissions []string
	Scope       Scope
}

// Scopes lists where the permission applies. everywhere is true when one of the user's roles holds it without limits.
func (a *Access) Scopes(permission string) (scopes []Scope, everywhere bool) {
	if a.Super {
		return nil, true
	}
	for _, g := range a.Grants {
		if !slices.Contains(g.Permissions, permission) {
			continue
		}
		if g.Scope.Everywhere() {
			return nil, true
		}
		scopes = append(scopes, g.Scope)
	}

	return scopes, false
}

func (a *Access) Can(permission string, target Target) bool {
	scopes, everywhere := a.Scopes(permission)
	if everywhere {
		return true
	}

	return slices.ContainsFunc(scopes, func(s Scope) bool { return s.covers(target) })
}

// Keys lists every permission the user holds somewhere.
func (a *Access) Keys(all []string) []string {
	if a.Super {
		return all
	}
	var keys []string
	for _, g := range a.Grants {
		for _, p := range g.Permissions {
			if !slices.Contains(keys, p) {
				keys = append(keys, p)
			}
		}
	}
	slices.Sort(keys)

	return keys
}

// OnlyTeaches reports whether teaching is all the user's staff work, so the teacher panel is their home.
func (a *Access) OnlyTeaches() bool {
	teaches := false
	for _, g := range a.Grants {
		switch g.Role {
		case TeacherRole:
			teaches = true
		case StudentRoleSlug:
		default:
			return false
		}
	}

	return teaches && !a.Super
}

// Access loads the user's roles once per request.
func (u *User) Access(ctx context.Context) (*Access, error) {
	if u.access != nil {
		return u.access, nil
	}

	held, err := model.Query[UserRole]().With("role.permissions").WhereEq("user_id", u.ID).Get(ctx)
	if err != nil {
		return nil, err
	}

	access := &Access{}
	for _, ur := range held {
		if ur.Role == nil {
			continue
		}
		if ur.Role.Slug == SuperAdminRole {
			access.Super = true
		}
		keys := ur.Role.Keys()
		if !ur.Scope.V.Everywhere() {
			keys = slices.DeleteFunc(keys, func(k string) bool { return slices.Contains(permissions.WholeSite, k) })
		}
		access.Grants = append(access.Grants, Grant{Role: ur.Role.Slug, Name: ur.Role.NameEn, Permissions: keys, Scope: ur.Scope.V})
	}
	u.access = access

	return access, nil
}

// Forget drops the loaded roles, after they change in the same request.
func (u *User) Forget() {
	u.access = nil
}

// Can reports whether the user holds the permission for the target. Use Anywhere to ask whether they hold it in any scope.
// A failed lookup denies and is logged; use Allowed in handlers to return the error instead.
func (u *User) Can(ctx context.Context, permission string, target Target) bool {
	access, err := u.Access(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "load user roles", "user", u.ID, "error", err)
		return false
	}

	return access.Can(permission, target)
}

// IsSuperAdmin reports whether the user holds the Super admin role.
func (u *User) IsSuperAdmin(ctx context.Context) bool {
	access, err := u.Access(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "load user roles", "user", u.ID, "error", err)
		return false
	}

	return access.Super
}

// Allowed is the policy for a named permission, optionally on a target.
func Allowed(permission string, target Target) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		access, err := user.Access(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(access.Can(permission, target))
	}
}

// StudentTarget is a student's level, track, district and school, for scope checks on their account.
func StudentTarget(ctx context.Context, userID int64) (Target, error) {
	rows, err := db.Select[struct {
		Level       *string `db:"level"`
		Track       *string `db:"track"`
		District    *string `db:"district"`
		Institution *string `db:"institution"`
	}](ctx, "select level, track, district, institution from students where user_id = ?", userID)
	if err != nil {
		return Target{}, err
	}

	// A student who has not picked anything yet only matches scopes that leave those dimensions open.
	target := Target{Levels: []string{""}, Tracks: []string{""}, Districts: []string{""}, Schools: []string{""}}
	if len(rows) == 1 {
		row := rows[0]
		target = Target{Levels: one(row.Level), Tracks: one(row.Track), Districts: one(row.District), Schools: one(row.Institution)}
	}

	return target, nil
}

func one(s *string) []string {
	if s == nil {
		return []string{""}
	}

	return []string{*s}
}
