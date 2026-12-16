// Package phoneverificationcodes texts a new verification code to a signed-in student whose number is not verified yet.
package phoneverificationcodes

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Phone == nil || user.PhoneVerifiedAt != nil {
		return auth.RedirectIntended("/dashboard")
	}

	err := actions.TextCode(r, *user.Phone, r.IP())
	switch {
	case errors.Is(err, actions.ErrTooManyCodes), errors.Is(err, actions.ErrResendTooSoon):
		return web.Invalid("code", err.Error())
	case err != nil:
		r.Report(err)
		return web.Invalid("code", "We could not send the SMS right now. Try again in a few minutes.")
	}

	inertia.Flash(r, "toast", "We sent you a new code.")

	return web.Back()
}
