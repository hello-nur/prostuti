// Package twofactor lets staff turn on sign-in codes from an authenticator app.
package twofactor

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/gate"
	"app/models"
	"app/settings"
	"app/twofactor"
)

// pendingSecret holds the new secret between showing the QR code and confirming the first code...
const pendingSecret = "two_factor_pending"

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"enabled": user.HasTwoFactor(), "required": user.RequiresTwoFactor(cfg.StaffTwoFactor)}
	if !user.HasTwoFactor() {
		secret, ok := r.Session().Value[string](pendingSecret)
		if !ok {
			if secret, err = twofactor.NewSecret(); err != nil {
				return web.Fail(err)
			}
			r.Session().Put(pendingSecret, secret)
		}
		props["secret"] = secret
		props["url"] = twofactor.URL(cfg.Website.NameEn, user.Contact(), secret)
	}

	return inertia.Render("TwoFactor/Edit", props)
}

type Confirmation struct {
	Code string `json:"code"`
}

func (f *Confirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Digits(6)))
}

// Update turns two-factor on once the staff member types a code from their app.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	secret, ok := r.Session().Value[string](pendingSecret)
	if !ok || user.HasTwoFactor() {
		return web.RedirectRoute("two-factor.edit")
	}

	form, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}
	if !twofactor.Valid(secret, form.Code, date.Now(r)) {
		return web.Invalid("code", "That code is not right. Check your phone's clock and try the newest code.")
	}

	codes, err := twofactor.RecoveryCodes(8)
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, user, db.Values{
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": codes,
		"two_factor_confirmed_at":   date.Now(r),
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "two_factor.enabled", "user", user.ID, nil); err != nil {
		return web.Fail(err)
	}

	r.Session().Forget(pendingSecret)
	r.Session().Put(gate.PassedTwoFactor, strconv.FormatInt(user.ID, 10))
	inertia.Flash(r, "recoveryCodes", codes)
	inertia.Flash(r, "toast", "Two-factor sign-in is on.")

	return web.RedirectRoute("two-factor.edit")
}

// Destroy turns two-factor off, unless admins require it for staff.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if user.HasTwoFactor() {
		passed, _ := r.Session().Value[string](gate.PassedTwoFactor)
		if passed != strconv.FormatInt(user.ID, 10) {
			return web.RedirectRoute("two-factor.challenge")
		}
	}
	if user.IsStaff() && user.RequiresTwoFactor(cfg.StaffTwoFactor) {
		return web.Invalid("code", "Admins require two-factor sign-in for staff, so it cannot be turned off.")
	}

	err = model.Update(r, user, db.Values{"two_factor_secret": nil, "two_factor_recovery_codes": nil, "two_factor_confirmed_at": nil})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "two_factor.disabled", "user", user.ID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Two-factor sign-in is off.")

	return web.RedirectRoute("two-factor.edit")
}
