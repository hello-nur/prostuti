// Package groupmembers lets a student ask to join a study group with its code, or join a public one, and its leader or a moderator quiet or remove a member.
package groupmembers

import (
	"errors"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/lang"
	"app/models"
)

type Form struct {
	Code string `json:"code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(12)))
}

// Join asks to join the group with the code, for the website and the app. Pending is true while the leader has to answer.
func Join(r *web.Request, user *models.User) (group *models.StudyGroup, pending bool, resp *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, false, web.Fail(err)
	}
	group, pending, err = actions.JoinGroup(r, user, strings.ToUpper(strings.TrimSpace(form.Code)))
	var broken actions.GroupRule
	switch {
	case errors.Is(err, actions.ErrNoSuchCode):
		return nil, false, web.Invalid("code", "No group has this code.")
	case errors.As(err, &broken):
		return nil, false, web.Invalid("code", broken.Error())
	case err != nil:
		return nil, false, web.Fail(err)
	}

	return group, pending, nil
}

func Store(r *web.Request) *web.Response {
	group, pending, resp := Join(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}
	if pending {
		lang.Flash(r, "toast", "Sent. The group's leader will let you in. · পাঠানো হয়েছে। গ্রুপের লিডার তোমাকে ঢুকতে দেবে।")
	} else {
		lang.Flash(r, "toast", "You joined "+group.Name+".")
	}

	return web.Back()
}

// Enter joins a public group, after its page showed the student its rules.
func Enter(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.StudyGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.JoinOpenGroup(r, models.CurrentUser(r).ID, &group); err != nil {
		return studygroups.Refuse(err)
	}
	if studygroups.IsApp(r) {
		return web.NoContent()
	}
	lang.Flash(r, "toast", "You joined "+group.Name+". · তুমি “"+group.Name+"” গ্রুপে যোগ দিয়েছ।")

	return web.RedirectRoute("groups.show", "group", group.ID)
}

// Agree notes that the member read the group's rules.
func Agree(r *web.Request) *web.Response {
	group, resp := studygroups.Mine(r)
	if resp != nil {
		return resp
	}
	if err := actions.AgreeToRules(r, group.ID, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "")
}

type Quiet struct {
	Silent bool `json:"silent"`
}

// Update stops a member from posting for a week, or lets them write again.
func Update(r *web.Request) *web.Response {
	group, resp := studygroups.Run(r)
	if resp != nil {
		return resp
	}
	member, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Quiet]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MayQuiet(r, &group, models.CurrentUser(r).ID, int64(member)); err != nil {
		return studygroups.Refuse(err)
	}
	if err := actions.SilenceMember(r, &group, int64(member), form.Silent); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "Saved. · সংরক্ষণ হয়েছে।")
}

// Destroy removes a member. A leader leaves through the group itself.
func Destroy(r *web.Request) *web.Response {
	group, resp := studygroups.Run(r)
	if resp != nil {
		return resp
	}
	member, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MayQuiet(r, &group, models.CurrentUser(r).ID, int64(member)); err != nil {
		return studygroups.Refuse(err)
	}
	if err := actions.RemoveMember(r, &group, int64(member)); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "Removed from the group. · গ্রুপ থেকে সরানো হয়েছে।")
}
