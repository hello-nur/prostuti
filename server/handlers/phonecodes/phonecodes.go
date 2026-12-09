// Package phonecodes texts a one-time sign-in code to a student's phone.
package phonecodes

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/smsgateway"
)

// SessionKey holds the number a code was sent to, until the student types the code...
const SessionKey = "login_phone"

type PhoneNumber struct {
	Phone string `json:"phone"`
}

func (f *PhoneNumber) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, rule.Required, rule.Max(20)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PhoneNumber]()
	if err != nil {
		return web.Fail(err)
	}

	phone, err := smsgateway.Normalize(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter your 11-digit mobile number, such as 01712345678.")
	}

	err = actions.SendPhoneCode(r, phone, r.IP())
	switch {
	case errors.Is(err, actions.ErrPhoneLoginOff):
		return web.Abort(404)
	case errors.Is(err, actions.ErrTooManyCodes), errors.Is(err, actions.ErrResendTooSoon):
		return web.Invalid("phone", err.Error())
	case err != nil:
		r.Report(err)
		return web.Invalid("phone", "We could not send the SMS right now. Try again in a few minutes.")
	}

	r.Session().Put(SessionKey, phone)

	return web.RedirectRoute("login.code")
}
