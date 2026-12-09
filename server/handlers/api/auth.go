package api

import (
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/settings"
	"app/smsgateway"
)

// User is the request guard for the app: it finds the user whose token the Authorization header carries.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	entry, err := model.Query[models.APIToken]().WhereEq("token_hash", actions.TokenHash(token)).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user, err := model.Query[models.User]().With("student").WhereNull("blocked_at").Find(r, entry.UserID)
	if err == nil {
		now := date.Now(r)
		if entry.LastUsedAt == nil || now.Sub(*entry.LastUsedAt) > 10*time.Minute {
			if err := model.Update(r, &entry, db.Values{"last_used_at": now}); err != nil {
				return nil, err
			}
		}
	}

	return auth.Found(&user, err)
}

type signedIn struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func issue(r *web.Request, user *models.User, device string) *web.Response {
	if user.BlockedAt != nil {
		return web.JSON(map[string]string{"message": "This account is blocked. Contact Prostuti support."}).WithStatus(403)
	}

	token, err := actions.IssueToken(r, user, device)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(signedIn{Token: token, User: user}).WithStatus(201)
}

type GoogleSignIn struct {
	IDToken string `json:"id_token"`
	Device  string `json:"device"`
}

func (f *GoogleSignIn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDToken, rule.Required, rule.Max(4096)),
		rule.Field(&f.Device, rule.Max(100)),
	)
}

// GoogleLogin trades an ID token from Google Sign-In on Android for a Prostuti token.
func GoogleLogin(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.GoogleLogin || !services.From(r).GoogleReady {
		return web.Abort(404)
	}

	form, err := r.Validate[GoogleSignIn]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := actions.GoogleProfile(r, form.IDToken)
	if errors.Is(err, actions.ErrBadGoogleToken) {
		return web.Invalid("id_token", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.FindOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}

	return issue(r, user, form.Device)
}

type PhoneNumber struct {
	Phone string `json:"phone"`
}

func (f *PhoneNumber) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, rule.Required, rule.Max(20)))
}

// SendCode texts a sign-in code to the student's phone.
func SendCode(r *web.Request) *web.Response {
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

	return web.JSON(map[string]string{"phone": phone}).WithStatus(202)
}

type PhoneCode struct {
	Phone  string `json:"phone"`
	Code   string `json:"code"`
	Device string `json:"device"`
}

func (f *PhoneCode) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone, rule.Required, rule.Max(20)),
		rule.Field(&f.Code, rule.Required, rule.Digits(6)),
		rule.Field(&f.Device, rule.Max(100)),
	)
}

// VerifyCode checks the texted code and returns a token, creating the student on first sign-in.
func VerifyCode(r *web.Request) *web.Response {
	form, err := r.Validate[PhoneCode]()
	if err != nil {
		return web.Fail(err)
	}

	phone, err := smsgateway.Normalize(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter your 11-digit mobile number, such as 01712345678.")
	}

	user, err := actions.VerifyPhoneCode(r, phone, form.Code)
	switch {
	case errors.Is(err, actions.ErrWrongCode), errors.Is(err, actions.ErrCodeExpired):
		return web.Invalid("code", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	return issue(r, user, form.Device)
}

// Logout revokes the token the request was made with.
func Logout(r *web.Request) *web.Response {
	if _, err := db.Table("api_tokens").WhereEq("token_hash", actions.TokenHash(r.BearerToken())).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
