// Package profilephones changes the mobile number a person signs in with. While the site texts codes, the new number is
// saved only after its code is typed in.
package profilephones

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
	"app/smsgateway"
)

// waiting is the session key of the new number until its code is typed in.
const waiting = "new_phone"

// Waiting is the new number that still needs its code, or "".
func Waiting(r *web.Request) string {
	phone, _ := r.Session().Value[string](waiting)

	return phone
}

type Form struct {
	Phone           string `json:"phone"`
	CurrentPassword string `json:"current_password"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	// The number is how the account is recovered, so whoever changes it must know the password.
	return validation.For(f,
		rule.Field(&f.Phone, rule.Required, rule.Max(20)),
		rule.Field(&f.CurrentPassword, rule.When(models.CurrentUser(r).HasPassword(), rule.Required, auth.CurrentPassword)),
	), nil
}

// Store starts the change: it texts a code to the new number, or saves it at once when the site texts no codes.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	phone, err := smsgateway.Normalize(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter your 11-digit mobile number, such as 01712345678.")
	}
	if user.Phone != nil && *user.Phone == phone {
		return web.Invalid("phone", "This is already your number.")
	}
	used, err := taken(r, phone)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		return web.Invalid("phone", "This number already has an account.")
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.SMSOn() {
		if !user.HasPassword() {
			return web.Invalid("phone", "Add a password first, then change your number.")
		}
		if err := save(r, user, db.Values{"phone": phone, "phone_verified_at": nil}); err != nil {
			return web.Fail(err)
		}
		lang.Flash(r, "toast", "Your new number is saved.")

		return web.Back()
	}

	err = actions.TextCode(r, phone, r.IP())
	switch {
	case errors.Is(err, actions.ErrTooManyCodes), errors.Is(err, actions.ErrResendTooSoon):
		return web.Invalid("phone", err.Error())
	case err != nil:
		r.Report(err)
		return web.Invalid("phone", "We could not send the SMS right now. Try again in a few minutes.")
	}
	r.Session().Put(waiting, phone)
	lang.Flash(r, "toast", "We sent you a new code.")

	return web.Back()
}

type Code struct {
	Code string `json:"code"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Digits(6)))
}

// Update checks the code and saves the new number.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}
	phone := Waiting(r)
	if phone == "" {
		return web.Invalid("code", actions.ErrCodeExpired.Error())
	}
	err = actions.CheckPhoneCode(r, phone, form.Code)
	switch {
	case errors.Is(err, actions.ErrWrongCode), errors.Is(err, actions.ErrCodeExpired):
		return web.Invalid("code", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	// Someone may have signed up with the number while the code was on its way.
	used, err := taken(r, phone)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(waiting)
	if used {
		return web.Invalid("phone", "This number already has an account.")
	}
	if err := save(r, models.CurrentUser(r), db.Values{"phone": phone, "phone_verified_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Your new number is saved.")

	return web.Back()
}

// Destroy gives up a change that still waits for its code.
func Destroy(r *web.Request) *web.Response {
	r.Session().Forget(waiting)

	return web.Back()
}

// save keeps the new number. What staff change is in the audit log.
func save(r *web.Request, user *models.User, values db.Values) error {
	old := user.Phone
	if err := model.Update(r, user, values); err != nil || !user.IsStaff() {
		return err
	}

	return actions.Audit(r, "account.phone_changed", "user", user.ID, map[string]any{"from": old, "to": values["phone"]})
}

func taken(r *web.Request, phone string) (bool, error) {
	return model.Query[models.User]().WhereEq("phone", phone).Exists(r)
}
