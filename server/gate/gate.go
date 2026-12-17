// Package gate holds the route middleware that decides who reaches which pages.
package gate

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/settings"
)

// HasProfile sends students who have not picked their class or exam yet to the profile form.
// Staff without a study profile go to the admin panel instead: they only need one to try the student pages.
type HasProfile struct{}

func (HasProfile) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.HasProfile() {
		return next(r)
	}
	if user.IsStaff() {
		return web.RedirectRoute("admin.home")
	}

	return web.RedirectRoute("profile.edit")
}

// Verified sends students to verify their number or email first, when admins turned that on. Staff are never held back.
type Verified struct{}

func (Verified) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.IsStaff() {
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

// FreshPassword sends users who were given a temporary password to choose their own before anything else.
type FreshPassword struct{}

func (FreshPassword) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.MustChangePassword && user.IsStaff() {
		return web.RedirectRoute("password.edit")
	}

	return next(r)
}

// Staff lets only staff roles into the admin panel.
type Staff struct{}

func (Staff) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Reviewers lets only reviewers, content managers and admins through.
type Reviewers struct{}

func (Reviewers) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ReviewQuestions()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// ContentManagers lets only content managers and admins through.
type ContentManagers struct{}

func (ContentManagers) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageContent()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Admins lets only admins through.
type Admins struct{}

func (Admins) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageSite()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// PassedTwoFactor is the session key that holds the ID of the user who entered their authenticator code...
const PassedTwoFactor = "two_factor_passed"

// TwoFactor asks staff for their authenticator code once per session, and sends staff without one to set it up when admins require it.
type TwoFactor struct{}

func (TwoFactor) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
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
	if cfg.StaffTwoFactor {
		return web.RedirectRoute("two-factor.edit")
	}

	return next(r)
}

// ExamManagers lets only exam managers and admins through.
type ExamManagers struct{}

func (ExamManagers) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageExams()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
