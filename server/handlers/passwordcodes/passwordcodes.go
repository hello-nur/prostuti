// Package passwordcodes sets a new password with the code texted for a forgotten password, then signs the student in.
package passwordcodes

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/passwordresets"
	"app/lang"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	phone, ok := r.Session().Value[string](passwordresets.SessionKey)
	if !ok {
		return web.RedirectRoute("password.request")
	}

	return inertia.Render("Auth/ResetCode", inertia.Props{"phone": phone})
}

type NewPassword struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Digits(6)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Store(r *web.Request) *web.Response {
	phone, ok := r.Session().Value[string](passwordresets.SessionKey)
	if !ok {
		return web.RedirectRoute("password.request")
	}
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CheckPhoneCode(r, phone, form.Code)
	switch {
	case errors.Is(err, actions.ErrWrongCode), errors.Is(err, actions.ErrCodeExpired):
		return web.Invalid("code", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().With("student").WhereEq("phone", phone).WhereNull("blocked_at").First(r)
	if db.IsNotFound(err) {
		return web.Invalid("code", actions.ErrCodeExpired.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Login(r, &user, true, "password-reset"); err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	values := db.Values{"must_change_password": false}
	if user.PhoneVerifiedAt == nil {
		values["phone_verified_at"] = date.Now(r)
	}
	if err := model.Update(r, &user, values); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(passwordresets.SessionKey)

	lang.Flash(r, "toast", "Your new password is saved.")

	return web.Redirect("/dashboard")
}
