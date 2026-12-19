// Package classmembers lets a student join a teacher's class with its invite code.
package classmembers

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

// Join adds the student to the class, for the website and the app.
func Join(r *web.Request, user *models.User) (*models.Classroom, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	class, err := actions.JoinClassroom(r, user.ID, strings.ToUpper(strings.TrimSpace(form.Code)))
	if errors.Is(err, actions.ErrNoSuchCode) {
		return nil, web.Invalid("code", "No class has this code. Check it with your teacher.")
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	return class, nil
}

func Store(r *web.Request) *web.Response {
	class, resp := Join(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "You joined "+class.Name+".")

	return web.Back()
}
