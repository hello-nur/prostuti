package sociallogin

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Redirect(r *web.Request) *web.Response {
	return social.RedirectWith(r, social.Provider(r.PathValue("provider")), social.Options{
		Params: url.Values{"prompt": {"select_account"}},
	})
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := FindOrCreate(r, profile)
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

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard")
}

// FindOrCreate finds the user by their Google account, then by verified email, or creates a new student.
func FindOrCreate(ctx context.Context, profile *social.Profile) (*models.User, error) {
	user, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil {
		return &user, promote(ctx, &user)
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return nil, nil
	}

	user, err = model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
			Avatar:          optional(profile.Avatar),
		}
		if err := model.Create(ctx, &user); err != nil {
			return nil, err
		}

		return &user, promote(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	values := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
	if user.EmailVerifiedAt == nil {
		values["password"] = nil
		values["email_verified_at"] = date.Now(ctx)
	}
	if err := model.Update(ctx, &user, values); err != nil {
		return nil, err
	}

	return &user, promote(ctx, &user)
}

// promote makes the owner's emails (ADMIN_EMAILS) admins, so the first admin needs no database edits.
func promote(ctx context.Context, user *models.User) error {
	if user.Role == models.Admin || !slices.Contains(services.From(ctx).AdminEmails, strings.ToLower(user.Email)) {
		return nil
	}

	return model.Update(ctx, user, db.Values{"role": models.Admin})
}

func optional(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
