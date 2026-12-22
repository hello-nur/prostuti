// Package emailverifications asks a new student to open the link sent to their email, when admins turned on email verification.
package emailverifications

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

// Create is the page that asks the student to check their inbox.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Email == nil || user.EmailVerifiedAt != nil {
		return auth.RedirectIntended("/dashboard")
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{"email": *user.Email})
}

// Store sends a new link.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Email == nil || user.EmailVerifiedAt != nil {
		return auth.RedirectIntended("/dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "We sent you a new link.")

	return web.Back()
}

// Show handles the link the student opened.
func Show(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		lang.Flash(r, "error", "That link has expired or is not right. Ask for a new one.")
		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Your email is verified.")

	return auth.RedirectIntended("/dashboard")
}
