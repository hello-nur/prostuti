// Package groupinvites lets a leader invite a friend to a study group, and the friend say yes or no.
package groupinvites

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/models"
)

type Form struct {
	UserID int64 `json:"user_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required))
}

// Store invites one of the leader's friends.
func Store(r *web.Request) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.InviteToGroup(r, models.CurrentUser(r), &group, form.UserID); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "Invited. · ডাকা হয়েছে।")
}

// Update is the invited student's yes.
func Update(r *web.Request) *web.Response { return answer(r, true) }

// Destroy is their no. It also takes back a request to join that nobody has answered yet.
func Destroy(r *web.Request) *web.Response { return answer(r, false) }

func answer(r *web.Request, yes bool) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	group, err := actions.AnswerInvite(r, models.CurrentUser(r).ID, int64(id), yes)
	if err != nil {
		return studygroups.Refuse(err)
	}
	if yes && !studygroups.IsApp(r) {
		return web.RedirectRoute("groups.show", "group", group.ID)
	}

	return studygroups.Done(r, "")
}
