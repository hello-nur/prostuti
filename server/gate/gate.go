// Package gate holds the route middleware that decides who reaches which pages.
package gate

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

// Seen notes when someone was last here, so the people they chat and play with see who is online.
type Seen struct{}

func (Seen) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && actions.AdminBehind(r) == nil {
		if err := actions.MarkSeen(r, user); err != nil {
			return web.Fail(err)
		}
	}

	return next(r)
}

// Visits notes which page a student opened, when admins keep that.
type Visits struct{}

func (Visits) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if user := models.CurrentUser(r); user != nil && actions.AdminBehind(r) == nil && res != nil && res.Status < http.StatusMultipleChoices {
		if err := actions.RecordVisit(r, user); err != nil {
			// The page matters more than the note about it.
			r.Report(err)
		}
	}

	return res
}

// WantsToTeach is the session key set when someone signs up as a teacher, who needs no class of their own.
const WantsToTeach = "wants_to_teach"

// HasProfile sends students who have not picked their class or exam yet to the profile form.
// A parent who only follows a child goes to the children page, and a teacher waiting for approval to their request. Staff without a study profile go to the admin panel instead: they only need one to try the student pages.
type HasProfile struct{}

func (HasProfile) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.HasProfile() {
		return next(r)
	}
	if user.IsStaff() {
		return web.RedirectRoute("admin.home")
	}
	if user.IsParent {
		return web.RedirectRoute("parent.index")
	}

	if wants, _ := r.Session().Value[bool](WantsToTeach); wants {
		return web.RedirectRoute("teach.create")
	}
	applied, err := model.Query[models.TeacherApplication]().WhereEq("user_id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if applied {
		return web.RedirectRoute("teach.create")
	}

	return web.RedirectRoute("profile.class.edit")
}

// Verified sends students to verify their number or email first, when admins turned that on. Staff are never held back,
// and neither is an admin who is logged in as the student: the code went to the student's phone or email.
type Verified struct{}

func (Verified) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.IsStaff() || actions.AdminBehind(r) != nil {
		return next(r)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if cfg.SMSVerify && user.Phone != nil && user.PhoneVerifiedAt == nil {
		return web.RedirectRoute("phone.verify")
	}
	if cfg.EmailVerify && user.Email != nil && user.EmailVerifiedAt == nil {
		return web.RedirectRoute("verification.notice")
	}

	return next(r)
}

// SupportSignIn tells a visitor who opens Support why they are asked to sign in first.
type SupportSignIn struct{}

func (SupportSignIn) Handle(r *web.Request, next web.Next) *web.Response {
	if models.CurrentUser(r) == nil {
		lang.Flash(r, "toast", "Sign in to message support.")
	}

	return next(r)
}

// FreshPassword sends users who were given a temporary password to choose their own before anything else.
type FreshPassword struct{}

func (FreshPassword) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.MustChangePassword && user.IsStaff() && actions.AdminBehind(r) == nil {
		return web.RedirectRoute("password.edit")
	}

	return next(r)
}

// Can lets through users who hold at least one of the named permissions, in any scope. Handlers narrow lists and records to the scope.
func Can(permissions ...string) web.Middleware {
	return can(permissions)
}

type can []string

func (c can) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}
	access, err := user.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, p := range c {
		if access.Can(p, models.Anywhere) {
			return next(r)
		}
	}

	return web.Fail(auth.Allow(false))
}

// PassedTwoFactor is the session key that holds the ID of the user who entered their authenticator code...
const PassedTwoFactor = "two_factor_passed"

// TwoFactor asks staff for their authenticator code once per session, and sends staff without one to set it up when admins require it.
// An admin who is logged in as them gave a code of their own.
type TwoFactor struct{}

func (TwoFactor) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || actions.AdminBehind(r) != nil {
		return next(r)
	}

	if user.HasTwoFactor() {
		if passed, _ := r.Session().Value[string](PassedTwoFactor); passed != strconv.FormatInt(user.ID, 10) {
			return web.RedirectRoute("two-factor.challenge")
		}
		return next(r)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if user.RequiresTwoFactor(cfg.StaffTwoFactor) {
		return web.RedirectRoute("two-factor.edit")
	}

	return next(r)
}

// StaffSession signs staff out once they have made no request for the minutes set in Settings, so a forgotten admin tab
// on a shared computer does not stay open. That holds for an admin who is logged in as a student too.
type StaffSession struct{}

func (StaffSession) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || (!user.IsStaff() && actions.AdminBehind(r) == nil) {
		return next(r)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	if cfg.StaffSessionMinutes > 0 {
		seen, ok := r.Session().Value[int64](actions.StaffSeenAt)
		if ok && now.Sub(time.Unix(seen, 0)) > time.Duration(cfg.StaffSessionMinutes)*time.Minute {
			if err := actions.Audit(r, "staff.session_expired", "user", user.ID, map[string]any{"minutes": cfg.StaffSessionMinutes}); err != nil {
				return web.Fail(err)
			}
			if err := actions.Logout(r); err != nil {
				return web.Fail(err)
			}
			inertia.Flash(r, "toast", "You were signed out after a quiet spell. Sign in again.")

			return web.RedirectRoute("staff.login")
		}
	}
	r.Session().Put(actions.StaffSeenAt, now.Unix())

	return next(r)
}
