// Package admingroupbans lets staff close a study group to its members, and open it again.
package admingroupbans

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(300)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	return set(r, strings.TrimSpace(form.Reason), "study_group.banned", "Group banned. Its members see the reason.")
}

func Destroy(r *web.Request) *web.Response {
	return set(r, "", "study_group.unbanned", "The group is open again.")
}

func set(r *web.Request, reason, event, toast string) *web.Response {
	group, err := model.FromRoute[models.StudyGroup](r, "study_group")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.BanGroup(r, &group, reason); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, event, "study_group", group.ID, map[string]any{"name": group.Name, "key": group.Key, "reason": reason}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
