// Package passwordresets starts a forgotten-password reset: a code texted to the student's phone, or a link sent to their verified email.
package passwordresets

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

// SessionKey holds the number a reset code was sent to, until the student types the code and a new password.
const SessionKey = "reset_phone"

func Create(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/ForgotPassword", inertia.Props{
		"bySMS":   cfg.SMSOn(),
		"byEmail": cfg.EmailOn(),
	})
}

type Request struct {
	Login string `json:"login"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Login, rule.Required, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Request]()
	if err != nil {
		return web.Fail(err)
	}

	login := actions.LoginName(form.Login)
	switch {
	case login == "":
		return web.Invalid("login", "Enter your 11-digit mobile number, such as 01712345678, or your email.")
	case strings.HasPrefix(login, "+"):
		if !cfg.SMSOn() {
			return web.Invalid("login", "Resetting by SMS is not available right now. If you are still signed in on another device, message support from there.")
		}
		return byCode(r, login)
	default:
		if !cfg.EmailOn() {
			return web.Invalid("login", "Resetting by email is not available right now. Use your mobile number, or message support from a device where you are still signed in.")
		}
		return byLink(r, login)
	}
}

// byCode texts a code only when the number has an account, but answers the same either way so the page never reveals who studies here.
func byCode(r *web.Request, phone string) *web.Response {
	exists, err := model.Query[models.User]().WhereEq("phone", phone).WhereNull("blocked_at").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		err := actions.TextCode(r, phone, r.IP())
		switch {
		case errors.Is(err, actions.ErrTooManyCodes), errors.Is(err, actions.ErrResendTooSoon):
			return web.Invalid("login", err.Error())
		case err != nil:
			r.Report(err)
			return web.Invalid("login", "We could not send the SMS right now. Try again in a few minutes.")
		}
	}

	r.Session().Put(SessionKey, phone)

	return web.RedirectRoute("password.code")
}

// byLink emails a reset link only to an address the student proved is theirs.
func byLink(r *web.Request, email string) *web.Response {
	err := auth.SendResetLinkWith(r, email, func(ctx context.Context, user *models.User, link string) error {
		if user.EmailVerifiedAt == nil {
			return nil
		}
		return mail.To(user).Queue(ctx, auth.ResetPasswordEmail{URL: link})
	})
	if err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "If that email is confirmed on an account, we sent it a link. Check your inbox and spam folder. If nothing comes, contact us.")

	return web.Back()
}
