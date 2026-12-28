// Package adminusers is one list of every account (students, teachers and staff) with their roles, scopes and access.
package adminusers

import (
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/profile"
	"app/models"
	"app/permissions"
	"app/settings"
)

type Filters struct {
	Search   string `json:"search"`
	RoleID   int64  `json:"role_id"`
	Level    string `json:"level"`
	Track    string `json:"track"`
	District string `json:"district"`
	Blocked  bool   `json:"blocked"`
	PerPage  int    `json:"per_page"`
}

// PerPage are the numbers of accounts a page can show, the usual one first.
var PerPage = []int{15, 30, 50, 100}

type listedUser struct {
	models.User
	Roles           []models.UserRole `json:"roles"`
	TwoFactor       bool              `json:"two_factor"`
	TwoFactorPolicy string            `json:"two_factor_policy"`
	Streak          int               `json:"streak"`
	BestRun         int               `json:"best_streak"`
	XP              int               `json:"xp"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(PerPage, filters.PerPage) {
		filters.PerPage = PerPage[0]
	}
	me := models.CurrentUser(r)
	access, err := me.Access(r)
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.User]().With("student")

	// Staff managers see every staff account; students.view shows the students in its scope.
	manageStaff := access.Can(permissions.StaffManage, models.Anywhere)
	scopes, everywhere := access.Scopes(permissions.StudentsView)
	seeStudents := everywhere || len(scopes) > 0
	switch {
	case manageStaff && !seeStudents:
		q = q.WhereNe("role", models.StudentRole)
	case !manageStaff:
		q = actions.InStudentScope(q.WhereEq("role", models.StudentRole), "id", scopes, everywhere)
	case !everywhere:
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return actions.InStudentScope(q.WhereEq("role", models.StudentRole), "id", scopes, false).OrWhereNe("role", models.StudentRole)
		})
	}

	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", like, false).OrWhereLike("email", like, false).OrWhereLike("phone", like, false)
		})
	}
	if filters.RoleID != 0 {
		q = q.WhereRaw("id in (select user_id from user_roles where role_id = ?)", filters.RoleID)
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

	users, err := q.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(users.Items()))
	for _, u := range users.Items() {
		ids = append(ids, u.ID)
	}
	held, err := model.Query[models.UserRole]().WhereIn("user_id", ids).OrderBy("role_id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	byUser := map[int64][]models.UserRole{}
	for _, ur := range held {
		byUser[ur.UserID] = append(byUser[ur.UserID], ur)
	}

	roles, err := model.Query[models.Role]().With("permissions").OrderByDesc("is_system").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	type roleOption struct {
		ID     int64    `json:"id"`
		Slug   string   `json:"slug"`
		NameEn string   `json:"name_en"`
		NameBn string   `json:"name_bn"`
		Keys   []string `json:"keys"`
	}
	options := make([]roleOption, len(roles))
	for i, role := range roles {
		options[i] = roleOption{ID: role.ID, Slug: role.Slug, NameEn: role.NameEn, NameBn: role.NameBn, Keys: role.Keys()}
	}

	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] { return q.OrderBy("sort") }).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := model.Query[models.Subject]().OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	progress, err := db.Select[struct {
		UserID  int64      `db:"user_id"`
		Current int        `db:"current"`
		Best    int        `db:"best"`
		Last    *time.Time `db:"last_active_on"`
		Freezes int        `db:"freezes"`
		XP      int        `db:"xp"`
	}](r, `select u.id as user_id, coalesce(s.current, 0) as current, coalesce(s.best, 0) as best, s.last_active_on,
		coalesce(s.freezes, 0) as freezes, cast(coalesce((select sum(points) from xp_events x where x.user_id = u.id), 0) as integer) as xp
		from users u left join streaks s on s.user_id = u.id where u.id = any(?)`, ids)
	if err != nil {
		return web.Fail(err)
	}
	today := actions.Today(r)
	type standing struct{ streak, best, xp int }
	byStanding := map[int64]standing{}
	for _, p := range progress {
		live := actions.LiveStreak(models.Streak{Current: p.Current, Best: p.Best, LastActiveOn: p.Last, Freezes: p.Freezes}, today)
		byStanding[p.UserID] = standing{live.Current, p.Best, p.XP}
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users", inertia.Props{
		"users": users.WithQueryString().Map(func(u models.User) listedUser {
			s := byStanding[u.ID]
			return listedUser{
				User: u, Roles: byUser[u.ID], TwoFactor: u.HasTwoFactor(), TwoFactorPolicy: u.TwoFactorPolicy,
				Streak: s.streak, BestRun: s.best, XP: s.xp,
			}
		}),
		"filters":  filters,
		"per_page": PerPage,
		// login_as_full says whether logging in as someone lets the admin use everything or only look.
		"login_as_full": cfg.LoginAsFull,
		"roles":         options,
		"levels":        levels,
		"subjects":      subjects,
		"districts":     profile.Districts,
		"can": map[string]bool{
			"assign":         manageStaff,
			"block":          manageStaff || access.Can(permissions.StudentsBlock, models.Anywhere),
			"password":       manageStaff || access.Can(permissions.StudentsEdit, models.Anywhere),
			"super":          access.Super,
			"students":       seeStudents,
			"activity":       access.Can(permissions.StudentsActivity, models.Anywhere),
			"manage_roles":   access.Super,
			"see_audit":      access.Can(permissions.AuditView, models.Anywhere),
			"students_block": access.Can(permissions.StudentsBlock, models.Anywhere),
			"streak":         manageStaff || access.Can(permissions.StudentsEdit, models.Anywhere),
		},
	})
}

type TwoFactorChange struct {
	Policy         string `json:"two_factor_policy"`
	ResetTwoFactor bool   `json:"reset_two_factor"`
}

func (f *TwoFactorChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Policy, rule.When(f.Policy != "", rule.In(models.TwoFactorInherit, models.TwoFactorRequired, models.TwoFactorOptional))),
	)
}

func UpdateTwoFactor(r *web.Request) *web.Response {
	if !models.CurrentUser(r).IsSuperAdmin(r) {
		return web.Abort(403)
	}

	user, err := model.Query[models.User]().WhereNe("role", models.StudentRole).FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TwoFactorChange]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Policy == "" && !form.ResetTwoFactor {
		return web.Invalid("two_factor_policy", "Choose a two-factor policy or reset the authenticator.")
	}

	var policy *string
	if form.Policy != "" {
		policy = &form.Policy
	}
	if err := actions.ChangeAccount(r, &user, nil, user.BlockedAt != nil, form.ResetTwoFactor, policy); err != nil {
		return actions.Refused("two_factor_policy", err)
	}

	inertia.Flash(r, "toast", user.Name+" two-factor settings updated.")

	return web.Back()
}
