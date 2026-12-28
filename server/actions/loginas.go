package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

var (
	ErrLoginAsYourself = errors.New("this is your own account")
	ErrLoginAsAdmin    = errors.New("you cannot log in as another admin")
	ErrLoginAsBlocked  = errors.New("this account is blocked. Unblock it before you log in as them")
)

// loginAsKey is the session key that holds the Super admin who logged in as the session's user: their ID and a
// fingerprint of their password, so a new password ends the visit like it ends their other sessions.
const loginAsKey = "login_as_admin"

type adminBehind struct{}

// AdminBehind is the Super admin who is looking at the site as someone else, or nil when people use their own account.
func AdminBehind(ctx context.Context) *models.User {
	admin, _ := ctx.Value(adminBehind{}).(*models.User)

	return admin
}

func loginAsValue(admin *models.User) string {
	password := ""
	if admin.Password != nil {
		password = *admin.Password
	}
	sum := sha256.Sum256([]byte(password))

	return strconv.FormatInt(admin.ID, 10) + ":" + hex.EncodeToString(sum[:])
}

// FindAdminBehind puts the admin behind this session into the request. ok is false when there was one who may no longer
// be here.
func FindAdminBehind(r *web.Request) (req *web.Request, ok bool, err error) {
	value, visiting := r.Session().Value[string](loginAsKey)
	if !visiting {
		return r, true, nil
	}
	if models.CurrentUser(r) == nil {
		return r, false, nil
	}
	id, _, _ := strings.Cut(value, ":")
	admin, err := models.Users{}.Find(r, id)
	if err != nil {
		return r, false, err
	}
	if admin == nil || !admin.IsSuperAdmin(r) || loginAsValue(admin) != value {
		return r, false, nil
	}

	return r.WithContext(context.WithValue(r.Context(), adminBehind{}, admin)), true, nil
}

// LoginAs lets a Super admin look at the site as someone else. Their last sign-in stays as it is.
func LoginAs(r *web.Request, user *models.User) error {
	admin := models.CurrentUser(r)
	switch {
	case !admin.IsSuperAdmin(r):
		return ErrNotAllowed
	case user.ID == admin.ID:
		return ErrLoginAsYourself
	case user.Role == models.Admin || user.IsSuperAdmin(r):
		return ErrLoginAsAdmin
	case user.BlockedAt != nil:
		return ErrLoginAsBlocked
	}

	if err := Audit(r, "user.login_as", "user", user.ID, nil); err != nil {
		return err
	}
	if err := auth.Login(r, user, false); err != nil {
		return err
	}
	r.Session().Put(loginAsKey, loginAsValue(admin))
	inertia.ClearHistory(r)

	return nil
}

// ReturnToAdmin ends the visit and signs the admin back in to their own account.
func ReturnToAdmin(r *web.Request) error {
	admin := AdminBehind(r)
	if err := Audit(r, "user.login_as_ended", "user", models.CurrentUser(r).ID, nil); err != nil {
		return err
	}
	if err := auth.Login(r, admin, false); err != nil {
		return err
	}
	r.Session().Forget(loginAsKey)
	r.Session().Put(StaffSeenAt, date.Now(r).Unix())
	inertia.ClearHistory(r)

	return nil
}

// Logout signs out whoever uses this browser. Signing out also ends an account's remembered sign-ins on every device,
// so an admin behind another account goes back to their own first.
func Logout(r *web.Request) error {
	if AdminBehind(r) != nil {
		if err := ReturnToAdmin(r); err != nil {
			return err
		}
	}

	return auth.Logout(r)
}
