// Package grouppostreports lets a member report a post in a study group.
package grouppostreports

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/groupposts"
	"app/handlers/studygroups"
	"app/models"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(300)))
}

func Store(r *web.Request) *web.Response {
	_, post, resp := groupposts.Find(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if post.UserID == models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}
	if err := actions.ReportPost(r, models.CurrentUser(r).ID, &post, form.Reason); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "Thank you. Our team will look at it. · ধন্যবাদ। আমাদের টিম দেখবে।")
}
