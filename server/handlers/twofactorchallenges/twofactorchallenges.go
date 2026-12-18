// Package twofactorchallenges asks staff for their authenticator code once per session.
package twofactorchallenges

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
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
	"app/twofactor"
)

func Create(r *web.Request) *web.Response {
	if !models.CurrentUser(r).HasTwoFactor() {
		return web.RedirectRoute("admin.home")
	}

	return inertia.Render("TwoFactor/Challenge", nil)
}

type Answer struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (f *Answer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.When(f.RecoveryCode == "", rule.Required, rule.Digits(6))),
		rule.Field(&f.RecoveryCode, rule.Max(20)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !user.HasTwoFactor() {
		return web.RedirectRoute("admin.home")
	}

	form, err := r.Validate[Answer]()
	if err != nil {
		return web.Fail(err)
	}

	if form.RecoveryCode != "" {
		if resp := useRecoveryCode(r, user, form.RecoveryCode); resp != nil {
			return resp
		}
	} else if !twofactor.Valid(user.TwoFactorSecret.Value, form.Code, date.Now(r)) {
		if err := actions.Audit(r, "staff.two_factor_failed", "user", user.ID, map[string]any{"method": "code"}); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("code", "That code is not right. Try the newest code in your app.")
	}

	r.Session().Put(gate.PassedTwoFactor, strconv.FormatInt(user.ID, 10))

	return auth.RedirectIntended("/admin")
}

// useRecoveryCode accepts each recovery code once.
func useRecoveryCode(r *web.Request, user *models.User, code string) *web.Response {
	var codes []string
	if user.TwoFactorRecoveryCodes != nil {
		codes = user.TwoFactorRecoveryCodes.Value
	}

	code = strings.ToLower(strings.TrimSpace(code))
	i := slices.Index(codes, code)
	if i < 0 {
		if err := actions.Audit(r, "staff.two_factor_failed", "user", user.ID, map[string]any{"method": "recovery_code"}); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("recovery_code", "That recovery code is not right, or it was already used.")
	}

	left := slices.Delete(slices.Clone(codes), i, i+1)
	if err := model.Update(r, user, db.Values{"two_factor_recovery_codes": left}); err != nil {
		return web.Fail(err)
	}

	return nil
}
