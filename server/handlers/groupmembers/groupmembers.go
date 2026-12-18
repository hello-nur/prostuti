// Package groupmembers lets a student join a study group with its invite code.
package groupmembers

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Code string `json:"code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(12)))
}

// Join adds the student to a group, for the website and the app.
func Join(r *web.Request, user *models.User) (*models.StudyGroup, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	group, err := actions.JoinGroup(r, user.ID, strings.ToUpper(strings.TrimSpace(form.Code)))
	switch {
	case errors.Is(err, actions.ErrNoSuchCode):
		return nil, web.Invalid("code", "No group has this code.")
	case errors.Is(err, actions.ErrGroupFull):
		return nil, web.Invalid("code", "This group is full.")
	case errors.Is(err, actions.ErrAlreadyInGroups):
		return nil, web.Invalid("code", "You are in five groups already. Leave one first.")
	case err != nil:
		return nil, web.Fail(err)
	}

	return group, nil
}

func Store(r *web.Request) *web.Response {
	group, resp := Join(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "You joined "+group.Name+".")

	return web.Back()
}
