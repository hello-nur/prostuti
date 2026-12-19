// Package studygroups lets students start a study group with a shared weekly XP goal, and leave one.
package studygroups

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Name       string `json:"name"`
	WeeklyGoal int    `json:"weekly_goal"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(60)),
		rule.Field(&f.WeeklyGoal, rule.Required, rule.Between(50, 100000)),
	)
}

// Create starts a group, for the website and the app.
func Create(r *web.Request, user *models.User) (*models.StudyGroup, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	if bad := actions.BadName(r, form.Name); bad != "" {
		return nil, web.Invalid("name", bad)
	}
	group, err := actions.CreateGroup(r, user.ID, form.Name, form.WeeklyGoal)
	if errors.Is(err, actions.ErrAlreadyInGroups) {
		return nil, web.Invalid("name", "You are in five groups already. Leave one first.")
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	return group, nil
}

func Store(r *web.Request) *web.Response {
	if _, resp := Create(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "Group started. Share its invite code with friends.")

	return web.Back()
}

// Leave takes the student out of a group they belong to.
func Leave(r *web.Request, user *models.User) *web.Response {
	group, err := model.Query[models.StudyGroup]().
		WhereIn("id", db.Table("study_group_members").WhereEq("user_id", user.ID).Select("study_group_id")).FromRoute(r, "group")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.LeaveGroup(r, user.ID, &group); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	if resp := Leave(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "You left the group.")

	return web.Back()
}
