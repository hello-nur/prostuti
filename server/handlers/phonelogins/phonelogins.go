// Package phonelogins signs a student in with the code texted to their phone.
package phonelogins

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/phonecodes"
	"app/lang"
)

func Create(r *web.Request) *web.Response {
	phone, ok := r.Session().Value[string](phonecodes.SessionKey)
	if !ok {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/Code", inertia.Props{"phone": phone})
}

type Code struct {
	Code string `json:"code"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Digits(6)))
}

func Store(r *web.Request) *web.Response {
	phone, ok := r.Session().Value[string](phonecodes.SessionKey)
	if !ok {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.VerifyPhoneCode(r, phone, form.Code)
	switch {
	case errors.Is(err, actions.ErrWrongCode), errors.Is(err, actions.ErrCodeExpired):
		return web.Invalid("code", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	if user.BlockedAt != nil {
		lang.Flash(r, "error", "This account is blocked. Contact Prostuti support.")
		return web.RedirectRoute("login")
	}

	if err := actions.Login(r, user, true, "phone"); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(phonecodes.SessionKey)

	return auth.RedirectIntended("/dashboard")
}
