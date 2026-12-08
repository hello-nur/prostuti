// Package gate holds the route middleware that decides who reaches which pages.
package gate

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// HasProfile sends students who have not picked their class or exam yet to the profile form.
type HasProfile struct{}

func (HasProfile) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && !user.HasProfile() {
		return web.RedirectRoute("profile.edit")
	}

	return next(r)
}

// Staff lets only teachers, reviewers and admins into the admin panel.
type Staff struct{}

func (Staff) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Reviewers lets only reviewers and admins through.
type Reviewers struct{}

func (Reviewers) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ReviewQuestions()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Admins lets only admins through.
type Admins struct{}

func (Admins) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageSite()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
