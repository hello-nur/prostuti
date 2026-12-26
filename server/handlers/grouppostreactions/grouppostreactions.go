// Package grouppostreactions sets a student's reaction to a post in a study group.
package grouppostreactions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/groupposts"
	"app/handlers/studygroups"
	"app/models"
)

// Form with an empty kind takes the reaction back.
type Form struct {
	Kind string `json:"kind"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Kind, rule.In(models.GroupReactions...)))
}

func Update(r *web.Request) *web.Response {
	_, post, resp := groupposts.Find(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReactToPost(r, models.CurrentUser(r).ID, post.ID, form.Kind); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "")
}
