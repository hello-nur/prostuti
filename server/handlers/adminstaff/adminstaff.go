// Package adminstaff lets admins add staff accounts and change their role, access and two-factor.
package adminstaff

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Role   string `json:"role"`
}

type listedStaff struct {
	models.User
	TwoFactor   bool          `json:"two_factor"`
	HasPassword bool          `json:"has_password"`
	Work        Contributions `json:"work"`
}

// Contributions count a staff member's questions: written, published of those, waiting for review, and reviewed.
type Contributions struct {
	UserID    int64 `json:"-" db:"user_id"`
	Written   int   `json:"written" db:"written"`
	Published int   `json:"published" db:"published"`
	InReview  int   `json:"in_review" db:"in_review"`
	Rejected  int   `json:"rejected" db:"rejected"`
	Reviewed  int   `json:"reviewed" db:"reviewed"`
}

func contributions(r *web.Request, ids []int64) (map[int64]Contributions, error) {
	rows, err := db.Select[Contributions](r, `select u.id as user_id,
			cast((select count(*) from questions q where q.created_by = u.id) as integer) as written,
			cast((select count(*) from questions q where q.created_by = u.id and q.status = ?) as integer) as published,
			cast((select count(*) from questions q where q.created_by = u.id and q.status = ?) as integer) as in_review,
			cast((select count(*) from questions q where q.created_by = u.id and q.status = ?) as integer) as rejected,
			cast((select count(*) from questions q where q.reviewed_by = u.id and coalesce(q.created_by, 0) <> u.id) as integer) as reviewed
		from users u where u.id = any(?)`, models.Published, models.InReview, models.Rejected, ids)
	if err != nil {
		return nil, err
	}

	out := make(map[int64]Contributions, len(rows))
	for _, row := range rows {
		out[row.UserID] = row
	}

	return out, nil
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.User]().WhereNe("role", models.StudentRole)
	if filters.Role != "" {
		q = q.WhereEq("role", filters.Role)
	}
	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", like, false).OrWhereLike("email", like, false).OrWhereLike("phone", like, false)
		})
	}

	staff, err := q.OrderBy("name").OrderBy("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(staff.Items()))
	for _, u := range staff.Items() {
		ids = append(ids, u.ID)
	}
	work, err := contributions(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Staff", inertia.Props{
		"staff": staff.WithQueryString().Map(func(u models.User) listedStaff {
			return listedStaff{User: u, TwoFactor: u.HasTwoFactor(), HasPassword: u.HasPassword(), Work: work[u.ID]}
		}),
		"filters": filters,
		"roles":   models.LegacyRoles,
	})
}

type NewStaff struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

func (f *NewStaff) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			rule.Message(model.Unique[models.User]("email"), "This email already has an account. Find it under Students and change its role there.")),
		rule.Field(&f.Role, rule.Required, rule.In(models.StaffRoleNames()...)),
		rule.Field(&f.Password, TemporaryPassword...),
	)
}

// TemporaryPassword is what an admin hands a staff member, who must replace it at their first sign-in.
var TemporaryPassword = []validation.Rule{rule.Required, rule.Min(10), hash.Password}

// Store creates a staff account with a temporary password. The admin vouches for the email, so a later Google sign-in with it links to this account.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewStaff]()
	if err != nil {
		return web.Fail(err)
	}

	role, err := actions.FindRole(r, form.Role)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MayGive(r, &role); err != nil {
		return actions.Refused("role", err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:               form.Name,
		Email:              &form.Email,
		EmailVerifiedAt:    new(date.Now(r)),
		Password:           &hashed,
		Role:               models.LegacyRole(form.Role),
		MustChangePassword: true,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "staff.created", "user", user.ID, map[string]any{"email": form.Email, "role": form.Role}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", form.Name+" can now sign in at /staff/login with the temporary password.")

	return web.RedirectRoute("admin.staff.index")
}

type Change struct {
	Role           string `json:"role"`
	Blocked        bool   `json:"blocked"`
	ResetTwoFactor bool   `json:"reset_two_factor"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required, rule.In(models.RoleNames()...)))
}

// Update changes a staff member's role (back to student too), blocks them, or updates their two-factor policy.
// Picking a role here gives the user only that role, everywhere; the Users screen gives several roles with scopes.
func Update(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().WhereNe("role", models.StudentRole).FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	return ChangeAccount(r, &user, form)
}

// ChangeAccount applies the older single-role form, shared with the Students page.
func ChangeAccount(r *web.Request, user *models.User, form Change) *web.Response {
	if user.ID == models.CurrentUser(r).ID && (form.Role != string(user.Role) || form.Blocked) {
		return web.Invalid("role", "You cannot remove your own admin access.")
	}

	var role *models.Role
	if form.Role != string(user.Role) {
		found, err := actions.FindRole(r, form.Role)
		if err != nil {
			return web.Fail(err)
		}
		role = &found
	}
	if err := actions.ChangeAccount(r, user, role, form.Blocked, form.ResetTwoFactor, nil); err != nil {
		return actions.Refused("role", err)
	}

	inertia.Flash(r, "toast", user.Name+" updated.")

	return web.Back()
}
