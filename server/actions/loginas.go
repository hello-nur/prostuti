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
	"app/settings"
)

var (
	ErrLoginAsYourself = errors.New("this is your own account")
	ErrLoginAsAdmin    = errors.New("you cannot log in as another admin")
	ErrLoginAsBlocked  = errors.New("this account is blocked. Unblock it before you log in as them")
)

// loginAsKey is the session key that holds the Super admin who logged in as the session's user: their ID and a
// fingerprint of their password, so a new password ends the visit like it ends their other sessions.
const loginAsKey = "login_as_admin"

// Visit is a Super admin's time in someone else's account.
type Visit struct {
	Admin *models.User
	// Full lets them use everything, which a setting decides. Otherwise they only look.
	Full bool
}

type visitKey struct{}

// VisitOf is the visit this request belongs to, or nil when people use their own account.
func VisitOf(ctx context.Context) *Visit {
	visit, _ := ctx.Value(visitKey{}).(*Visit)

	return visit
}

// AdminBehind is the Super admin who is logged in as someone else, or nil when people use their own account.
func AdminBehind(ctx context.Context) *models.User {
	if visit := VisitOf(ctx); visit != nil {
		return visit.Admin
	}

	return nil
}

// LooksOnly reports whether this is a visit that must change nothing.
func LooksOnly(ctx context.Context) bool {
	visit := VisitOf(ctx)

	return visit != nil && !visit.Full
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

	cfg, err := settings.Get(r)
	if err != nil {
		return r, false, err
	}
	visit := &Visit{Admin: admin, Full: cfg.LoginAsFull}

	return r.WithContext(context.WithValue(r.Context(), visitKey{}, visit)), true, nil
}

// LoginAs lets a Super admin use the site as someone else. Their last sign-in stays as it is.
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

	cfg, err := settings.Get(r)
	if err != nil {
		return err
	}
	changes := map[string]any{"view_only": !cfg.LoginAsFull}
	if err := Audit(r, "user.login_as", "user", user.ID, changes); err != nil {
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
