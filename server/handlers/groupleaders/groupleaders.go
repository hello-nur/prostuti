// Package groupleaders hands a study group over to another member.
package groupleaders

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
)

type Form struct {
	UserID int64 `json:"user_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required))
}

func Update(r *web.Request) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.HandOver(r, &group, form.UserID); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "Your group has a new leader. · তোমার গ্রুপের নতুন লিডার হয়েছে।")
}
