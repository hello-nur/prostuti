package sociallogin

import (
	"errors"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/settings"
)

func Redirect(r *web.Request) *web.Response {
	if resp := guard(r); resp != nil {
		return resp
	}

	return social.RedirectWith(r, social.Provider(r.PathValue("provider")), social.Options{
		Params: url.Values{"prompt": {"select_account"}},
	})
}

func Callback(r *web.Request) *web.Response {
	if resp := guard(r); resp != nil {
		return resp
	}

	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.FindOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "error", "Google did not confirm your email address, so we could not sign you in.")
		return web.RedirectRoute("login")
	}
	if user.BlockedAt != nil {
		inertia.Flash(r, "error", "This account is blocked. Contact Prostuti support.")
		return web.RedirectRoute("login")
	}

	if err := actions.Login(r, user, true, "google"); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard")
}

// guard sends students back to the login page when an admin has turned Google sign-in off.
func guard(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.GoogleLogin {
		inertia.Flash(r, "error", "Google sign-in is turned off. Use your phone number instead.")
		return web.RedirectRoute("login")
	}

	return nil
}
